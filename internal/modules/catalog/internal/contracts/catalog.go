package contracts

import (
	"context"
	"errors"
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

type UnitOfMeasure struct {
	ID   uuid.UUID
	Code string
	Name string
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
	ListUOMs(ctx context.Context) ([]UnitOfMeasure, error)
	ValidateItemUnit(ctx context.Context, itemID uuid.UUID, uomID uuid.UUID) error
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
