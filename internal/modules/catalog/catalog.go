package catalog

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	catalogpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/catalog/internal/adapters/postgres"
	catalogcontracts "github.com/osmai4603-collab/sales_backend/internal/modules/catalog/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

var (
	ErrItemNotFound         = errors.New("catalog item not found")
	ErrItemNotSellable      = errors.New("catalog item is not sellable")
	ErrInvalidUnitOfMeasure = errors.New("invalid unit of measure")
	ErrInvalidItemType      = errors.New("invalid item type")
	ErrInvalidTaxCode       = errors.New("invalid tax code")
	ErrItemInUse            = errors.New("catalog item is in use")
)

type ItemType string

const (
	GOODS   ItemType = "GOODS"
	SERVICE ItemType = "SERVICE"
)

type UnitConversion struct {
	ID               uuid.UUID
	Code             string
	Name             string
	ConversionFactor string
}

type SellableItem struct {
	ID         uuid.UUID
	TenantID   uuid.UUID
	CompanyID  uuid.UUID
	SKU        string
	ItemRef    string
	Name       string
	ItemType   ItemType
	BaseUOMID  uuid.UUID
	TaxCode    string
	IsSellable bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type CreateProduct struct {
	TenantID   uuid.UUID
	CompanyID  uuid.UUID
	SKU        string
	ItemRef    string
	Name       string
	ItemType   ItemType
	BaseUOMID  uuid.UUID
	TaxCode    string
	IsSellable bool
}

type CatalogService interface {
	CreateProduct(ctx context.Context, in CreateProduct) (SellableItem, error)
	DeactivateProduct(ctx context.Context, id uuid.UUID) error
	GetSellableItems(ctx context.Context) ([]SellableItem, error)
	GetProduct(ctx context.Context, id uuid.UUID) (SellableItem, error)
	ValidateItemUnit(ctx context.Context, itemID uuid.UUID, uomID uuid.UUID) error
}

type ProductSnapshot = catalogcontracts.ProductSnapshot
type CatalogReader = catalogcontracts.CatalogReader

func NewPostgresCatalogReader() CatalogReader { return catalogpostgres.NewCatalogReader() }

type catalogService struct {
	mu    sync.RWMutex
	items map[uuid.UUID]SellableItem
	units map[uuid.UUID]map[uuid.UUID]bool
}

func NewCatalogService() CatalogService {
	return &catalogService{items: make(map[uuid.UUID]SellableItem), units: make(map[uuid.UUID]map[uuid.UUID]bool)}
}

func NewPostgresCatalogService(uow db.UnitOfWork) CatalogService {
	return &postgresCatalogService{uow: uow}
}

type postgresCatalogService struct {
	uow db.UnitOfWork
}

func catalogScope(ctx context.Context) (uuid.UUID, uuid.UUID, error) {
	auth, ok := security.FromContext(ctx)
	if !ok || auth.TenantID == uuid.Nil || auth.CompanyID == uuid.Nil {
		return uuid.Nil, uuid.Nil, security.ErrInvalidScope
	}
	return auth.TenantID, auth.CompanyID, nil
}

func (s *postgresCatalogService) CreateProduct(ctx context.Context, in CreateProduct) (SellableItem, error) {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return SellableItem{}, err
	}
	in.TenantID, in.CompanyID = tenantID, companyID
	if err := ValidateProduct(in); err != nil {
		return SellableItem{}, err
	}
	item := SellableItem{
		ID: uuid.New(), TenantID: tenantID, CompanyID: companyID, SKU: in.SKU,
		ItemRef: in.ItemRef, Name: in.Name, ItemType: in.ItemType, BaseUOMID: in.BaseUOMID,
		TaxCode: in.TaxCode, IsSellable: in.IsSellable, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		var uomExists bool
		rows, err := tx.Query(ctx, `SELECT EXISTS(SELECT 1 FROM units_of_measure WHERE id=$1 AND tenant_id=$2 AND company_id=$3)`,
			in.BaseUOMID, tenantID, companyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if rows.Next() {
			if err := rows.Scan(&uomExists); err != nil {
				return err
			}
		}
		if !uomExists {
			return ErrInvalidUnitOfMeasure
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO products
				(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id,tax_code,is_sellable)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			item.ID, tenantID, companyID, in.SKU, in.ItemRef, in.Name, in.ItemType,
			in.BaseUOMID, in.TaxCode, in.IsSellable)
		if err != nil {
			return ErrInvalidTaxCode
		}
		return nil
	})
	if err != nil {
		return SellableItem{}, err
	}
	return item, nil
}

func (s *postgresCatalogService) DeactivateProduct(ctx context.Context, id uuid.UUID) error {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return err
	}
	return s.uow.WithinTx(ctx, func(tx db.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE products SET is_sellable=false,updated_at=now()
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3`, id, tenantID, companyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrItemNotFound
		}
		return nil
	})
}

func (s *postgresCatalogService) GetSellableItems(ctx context.Context) ([]SellableItem, error) {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]SellableItem, 0)
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id,coalesce(tax_code,''),
			       is_sellable,created_at,updated_at
			FROM products WHERE tenant_id=$1 AND company_id=$2 AND is_sellable=true
			ORDER BY created_at,id`, tenantID, companyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item SellableItem
			if err := rows.Scan(&item.ID, &item.TenantID, &item.CompanyID, &item.SKU, &item.ItemRef,
				&item.Name, &item.ItemType, &item.BaseUOMID, &item.TaxCode,
				&item.IsSellable, &item.CreatedAt, &item.UpdatedAt); err != nil {
				return err
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	return items, err
}

func (s *postgresCatalogService) GetProduct(ctx context.Context, id uuid.UUID) (SellableItem, error) {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return SellableItem{}, err
	}
	var item SellableItem
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id,coalesce(tax_code,''),
			       is_sellable,created_at,updated_at
			FROM products WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
			id, tenantID, companyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrItemNotFound
		}
		return rows.Scan(&item.ID, &item.TenantID, &item.CompanyID, &item.SKU, &item.ItemRef,
			&item.Name, &item.ItemType, &item.BaseUOMID, &item.TaxCode,
			&item.IsSellable, &item.CreatedAt, &item.UpdatedAt)
	})
	return item, err
}

func (s *postgresCatalogService) ValidateItemUnit(ctx context.Context, itemID, uomID uuid.UUID) error {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return err
	}
	return s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT p.is_sellable,EXISTS(
				SELECT 1 FROM units_of_measure u
				WHERE u.id=$2 AND u.tenant_id=$3 AND u.company_id=$4
			)
			FROM products p WHERE p.id=$1 AND p.tenant_id=$3 AND p.company_id=$4`,
			itemID, uomID, tenantID, companyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrItemNotFound
		}
		var sellable, unitExists bool
		if err := rows.Scan(&sellable, &unitExists); err != nil {
			return err
		}
		if !sellable {
			return ErrItemNotSellable
		}
		if !unitExists {
			return ErrInvalidUnitOfMeasure
		}
		return nil
	})
}

func (s *catalogService) CreateProduct(_ context.Context, in CreateProduct) (SellableItem, error) {
	if err := ValidateProduct(in); err != nil {
		return SellableItem{}, err
	}
	item := SellableItem{
		ID: uuid.New(), TenantID: in.TenantID, CompanyID: in.CompanyID, SKU: in.SKU,
		ItemRef: in.ItemRef, Name: in.Name, ItemType: in.ItemType, BaseUOMID: in.BaseUOMID,
		TaxCode: in.TaxCode, IsSellable: in.IsSellable, CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.items {
		if existing.TenantID == in.TenantID && existing.CompanyID == in.CompanyID &&
			(existing.SKU == in.SKU || existing.ItemRef == in.ItemRef) {
			return SellableItem{}, ErrInvalidTaxCode
		}
	}
	s.items[item.ID] = item
	s.units[item.ID] = map[uuid.UUID]bool{item.BaseUOMID: true}
	return item, nil
}

func (s *catalogService) DeactivateProduct(_ context.Context, id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[id]
	if !ok {
		return ErrItemNotFound
	}
	item.IsSellable = false
	item.UpdatedAt = time.Now()
	s.items[id] = item
	return nil
}

func (s *catalogService) GetSellableItems(_ context.Context) ([]SellableItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]SellableItem, 0)
	for _, item := range s.items {
		if item.IsSellable {
			items = append(items, item)
		}
	}
	return items, nil
}

func (s *catalogService) GetProduct(_ context.Context, id uuid.UUID) (SellableItem, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	if !ok {
		return SellableItem{}, ErrItemNotFound
	}
	return item, nil
}

func (s *catalogService) ValidateItemUnit(_ context.Context, itemID, uomID uuid.UUID) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[itemID]
	if !ok {
		return ErrItemNotFound
	}
	if !item.IsSellable {
		return ErrItemNotSellable
	}
	if !s.units[itemID][uomID] {
		return ErrInvalidUnitOfMeasure
	}
	return nil
}

func ValidateProduct(in CreateProduct) error {
	if in.SKU == "" || in.ItemRef == "" || in.Name == "" || in.BaseUOMID == uuid.Nil {
		return ErrInvalidUnitOfMeasure
	}
	if in.ItemType != GOODS && in.ItemType != SERVICE {
		return ErrInvalidItemType
	}
	if in.IsSellable && in.TaxCode == "" {
		return ErrInvalidTaxCode
	}
	return nil
}
