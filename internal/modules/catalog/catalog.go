package catalog

import (
	catalogpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/catalog/internal/adapters/postgres"
	catalogcontracts "github.com/osmai4603-collab/sales_backend/internal/modules/catalog/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

var (
	ErrItemNotFound         = catalogcontracts.ErrItemNotFound
	ErrItemNotSellable      = catalogcontracts.ErrItemNotSellable
	ErrInvalidUnitOfMeasure = catalogcontracts.ErrInvalidUnitOfMeasure
	ErrInvalidItemType      = catalogcontracts.ErrInvalidItemType
	ErrInvalidTaxCode       = catalogcontracts.ErrInvalidTaxCode
	ErrItemInUse            = catalogcontracts.ErrItemInUse
)

type ItemType = catalogcontracts.ItemType

const (
	GOODS   = catalogcontracts.GOODS
	SERVICE = catalogcontracts.SERVICE
)

type UnitConversion = catalogcontracts.UnitConversion
type UnitOfMeasure = catalogcontracts.UnitOfMeasure
type SellableItem = catalogcontracts.SellableItem
type CreateProduct = catalogcontracts.CreateProduct
type CatalogService = catalogcontracts.CatalogService

type ProductSnapshot = catalogcontracts.ProductSnapshot
type CatalogReader = catalogcontracts.CatalogReader

func NewPostgresCatalogReader() CatalogReader { return catalogpostgres.NewCatalogReader() }

func ValidateProduct(in CreateProduct) error { return catalogcontracts.ValidateProduct(in) }

func NewPostgresCatalogService(uow db.UnitOfWork) CatalogService {
	return catalogpostgres.NewCatalogService(uow)
}
