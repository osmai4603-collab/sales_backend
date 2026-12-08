package pricing

import (
	"context"

	"github.com/google/uuid"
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
	auth, ok := security.FromContext(ctx)
	if !ok || auth.TenantID == uuid.Nil || auth.CompanyID == uuid.Nil {
		return PricingBreakdown{}, security.ErrInvalidScope
	}
	resolved := req
	resolved.Lines = append([]LineQuote(nil), req.Lines...)
	err := e.uow.WithinTx(ctx, func(tx db.Tx) error {
		for i := range resolved.Lines {
			productID, err := uuid.Parse(resolved.Lines[i].ProductID)
			if err != nil {
				return ErrInvalidPricingAmount
			}
			rows, err := tx.Query(ctx, `
				SELECT pli.unit_price,pli.tax_rate
				FROM products p
				JOIN units_of_measure u ON u.id=p.base_uom_id
				JOIN price_list_items pli ON pli.product_id=p.id AND pli.uom_id=u.id
				JOIN price_lists pl ON pl.id=pli.price_list_id
				WHERE p.id=$1 AND p.tenant_id=$2 AND p.company_id=$3 AND p.is_sellable
				  AND u.tenant_id=$2 AND u.company_id=$3
				  AND pl.tenant_id=$2 AND pl.company_id=$3 AND pl.is_active
				  AND pl.currency=$4
				  AND pl.valid_from<=now() AND (pl.valid_to IS NULL OR pl.valid_to>=now())
				ORDER BY pl.priority,pl.valid_from DESC LIMIT 1`,
				productID, auth.TenantID, auth.CompanyID, req.Currency)
			if err != nil {
				return err
			}
			if !rows.Next() {
				rows.Close()
				return ErrInvalidPricingAmount
			}
			var unitPrice, taxRate decimal.Decimal
			if err := rows.Scan(&unitPrice, &taxRate); err != nil {
				rows.Close()
				return err
			}
			rows.Close()
			resolved.Lines[i].UnitPrice = unitPrice
			resolved.Lines[i].TaxRate = taxRate
		}
		return nil
	})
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
