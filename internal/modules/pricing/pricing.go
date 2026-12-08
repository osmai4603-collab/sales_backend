package pricing

import (
	"context"

	pricingpostgres "github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/adapters/postgres"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

var ErrInvalidPricingAmount = domain.ErrInvalidPricingAmount

type Money = domain.Money
type PricingRequest = domain.PricingRequest
type LineQuote = domain.LineQuote
type LinePricing = domain.LinePricing
type PricingBreakdown = domain.PricingBreakdown

type PricingEngine interface {
	QuoteLines(ctx context.Context, req PricingRequest) (PricingBreakdown, error)
	ValidateManualDiscount(discountPct string, maxRoleDiscountPct string) (bool, error)
}

type engine struct{ calculator domain.PricingCalculator }

func NewPricingEngine() PricingEngine { return engine{calculator: domain.PricingCalculator{}} }

func NewPostgresPricingEngine(uow db.UnitOfWork) PricingEngine {
	return postgresEngine{uow: uow, calculator: domain.PricingCalculator{}}
}

type postgresEngine struct {
	uow        db.UnitOfWork
	calculator domain.PricingCalculator
}

func (e postgresEngine) QuoteLines(ctx context.Context, req PricingRequest) (PricingBreakdown, error) {
	resolved, err := pricingpostgres.ResolveLines(ctx, e.uow, req, security.ErrInvalidScope, ErrInvalidPricingAmount)
	if err != nil {
		return PricingBreakdown{}, err
	}
	return e.calculator.Calculate(resolved)
}

func (postgresEngine) ValidateManualDiscount(discountPct string, maxRoleDiscountPct string) (bool, error) {
	return engine{}.ValidateManualDiscount(discountPct, maxRoleDiscountPct)
}

func (e engine) QuoteLines(_ context.Context, req PricingRequest) (PricingBreakdown, error) {
	return e.calculator.Calculate(req)
}

func (engine) ValidateManualDiscount(discountPct string, maxRoleDiscountPct string) (bool, error) {
	discount, err := parseDecimal(discountPct)
	if err != nil {
		return false, ErrInvalidPricingAmount
	}
	maximum, err := parseDecimal(maxRoleDiscountPct)
	if err != nil {
		return false, ErrInvalidPricingAmount
	}
	if discount.IsNegative() || discount.GreaterThan(decimalHundred()) || maximum.IsNegative() {
		return false, ErrInvalidPricingAmount
	}
	return discount.GreaterThan(maximum), nil
}

func decimalHundred() decimal.Decimal { return decimal.NewFromInt(100) }

func parseDecimal(value string) (decimal.Decimal, error) {
	parsed, err := decimal.NewFromString(value)
	if err != nil {
		return decimal.Zero, ErrInvalidPricingAmount
	}
	return parsed, nil
}
