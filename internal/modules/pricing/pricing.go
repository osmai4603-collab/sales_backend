package pricing

import (
	"context"

	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/domain"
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
