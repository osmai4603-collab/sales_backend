package catalog

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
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

type catalogService struct {
	mu    sync.RWMutex
	items map[uuid.UUID]SellableItem
	units map[uuid.UUID]map[uuid.UUID]bool
}

func NewCatalogService() CatalogService {
	return &catalogService{items: make(map[uuid.UUID]SellableItem), units: make(map[uuid.UUID]map[uuid.UUID]bool)}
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
