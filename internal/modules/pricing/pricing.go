package pricing

import (
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	pricingpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/adapters/postgres"
	pricingapplication "github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/application"
	pricingcontracts "github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

var ErrInvalidPricingAmount = domain.ErrInvalidPricingAmount

type Money = domain.Money
type PricingRequest = domain.PricingRequest
type LineQuote = domain.LineQuote
type LinePricing = domain.LinePricing
type PricingBreakdown = domain.PricingBreakdown
type PricingEngine = pricingapplication.Engine

type LinePriceSnapshot = pricingcontracts.LinePriceSnapshot
type PricingReader = pricingcontracts.PricingReader

func NewPostgresPricingReader() PricingReader { return pricingpostgres.NewPricingReader() }

func NewPricingEngine() PricingEngine {
	return pricingapplication.NewEngine()
}

func NewPostgresPricingEngine(uow db.UnitOfWork, catalogReader catalog.CatalogReader) PricingEngine {
	return pricingpostgres.NewEngine(uow, catalogReader)
}
