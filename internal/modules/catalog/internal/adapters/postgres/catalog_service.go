package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type catalogService struct {
	uow db.UnitOfWork
}

func NewCatalogService(uow db.UnitOfWork) contracts.CatalogService {
	return &catalogService{uow: uow}
}

func catalogScope(ctx context.Context) (uuid.UUID, uuid.UUID, error) {
	auth, ok := security.FromContext(ctx)
	if !ok || auth.TenantID == uuid.Nil || auth.CompanyID == uuid.Nil {
		return uuid.Nil, uuid.Nil, security.ErrInvalidScope
	}
	return auth.TenantID, auth.CompanyID, nil
}

func (s *catalogService) CreateProduct(ctx context.Context, in contracts.CreateProduct) (contracts.SellableItem, error) {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return contracts.SellableItem{}, err
	}
	in.TenantID, in.CompanyID = tenantID, companyID
	if err := contracts.ValidateProduct(in); err != nil {
		return contracts.SellableItem{}, err
	}
	item := contracts.SellableItem{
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
			return contracts.ErrInvalidUnitOfMeasure
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO products
				(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id,tax_code,is_sellable)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			item.ID, tenantID, companyID, in.SKU, in.ItemRef, in.Name, in.ItemType,
			in.BaseUOMID, in.TaxCode, in.IsSellable)
		if err != nil {
			return contracts.ErrInvalidTaxCode
		}
		return nil
	})
	if err != nil {
		return contracts.SellableItem{}, err
	}
	return item, nil
}

func (s *catalogService) ListUOMs(ctx context.Context) ([]contracts.UnitOfMeasure, error) {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return nil, err
	}
	uoms := make([]contracts.UnitOfMeasure, 0)
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT id,code,name
			FROM units_of_measure
			WHERE tenant_id=$1 AND company_id=$2
			ORDER BY code,id`, tenantID, companyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var uom contracts.UnitOfMeasure
			if err := rows.Scan(&uom.ID, &uom.Code, &uom.Name); err != nil {
				return err
			}
			uoms = append(uoms, uom)
		}
		return rows.Err()
	})
	return uoms, err
}

func (s *catalogService) DeactivateProduct(ctx context.Context, id uuid.UUID) error {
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
			return contracts.ErrItemNotFound
		}
		return nil
	})
}

func (s *catalogService) GetSellableItems(ctx context.Context) ([]contracts.SellableItem, error) {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]contracts.SellableItem, 0)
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
			var item contracts.SellableItem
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

func (s *catalogService) GetProduct(ctx context.Context, id uuid.UUID) (contracts.SellableItem, error) {
	tenantID, companyID, err := catalogScope(ctx)
	if err != nil {
		return contracts.SellableItem{}, err
	}
	var item contracts.SellableItem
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
			return contracts.ErrItemNotFound
		}
		return rows.Scan(&item.ID, &item.TenantID, &item.CompanyID, &item.SKU, &item.ItemRef,
			&item.Name, &item.ItemType, &item.BaseUOMID, &item.TaxCode,
			&item.IsSellable, &item.CreatedAt, &item.UpdatedAt)
	})
	return item, err
}

func (s *catalogService) ValidateItemUnit(ctx context.Context, itemID, uomID uuid.UUID) error {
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
			return contracts.ErrItemNotFound
		}
		var sellable, unitExists bool
		if err := rows.Scan(&sellable, &unitExists); err != nil {
			return err
		}
		if !sellable {
			return contracts.ErrItemNotSellable
		}
		if !unitExists {
			return contracts.ErrInvalidUnitOfMeasure
		}
		return nil
	})
}
