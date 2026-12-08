package pricing

import (
	pricingpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/adapters/postgres"
	pricingapplication "github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/application"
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

func NewPricingEngine() PricingEngine {
	return pricingapplication.NewEngine()
}

func NewPostgresPricingEngine(uow db.UnitOfWork) PricingEngine {
	return pricingpostgres.NewEngine(uow)
}
