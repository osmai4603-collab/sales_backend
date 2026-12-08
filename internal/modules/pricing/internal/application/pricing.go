package application

import (
	"context"

	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing/internal/domain"
	"github.com/shopspring/decimal"
)

type Engine interface {
	QuoteLines(context.Context, domain.PricingRequest) (domain.PricingBreakdown, error)
	ValidateManualDiscount(discountPct string, maxRoleDiscountPct string) (bool, error)
}

type engine struct{ calculator domain.PricingCalculator }

func NewEngine() Engine {
	return engine{calculator: domain.PricingCalculator{}}
}

func (e engine) QuoteLines(_ context.Context, req domain.PricingRequest) (domain.PricingBreakdown, error) {
	return e.calculator.Calculate(req)
}

func (engine) ValidateManualDiscount(discountPct string, maxRoleDiscountPct string) (bool, error) {
	discount, err := parseDecimal(discountPct)
	if err != nil {
		return false, domain.ErrInvalidPricingAmount
	}
	maximum, err := parseDecimal(maxRoleDiscountPct)
	if err != nil {
		return false, domain.ErrInvalidPricingAmount
	}
	if discount.IsNegative() || discount.GreaterThan(decimal.NewFromInt(100)) || maximum.IsNegative() {
		return false, domain.ErrInvalidPricingAmount
	}
	return discount.GreaterThan(maximum), nil
}

func parseDecimal(value string) (decimal.Decimal, error) {
	parsed, err := decimal.NewFromString(value)
	if err != nil {
		return decimal.Zero, domain.ErrInvalidPricingAmount
	}
	return parsed, nil
}
