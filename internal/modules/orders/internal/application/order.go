package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/domain"
	"github.com/shopspring/decimal"
)

type OrderRepository interface {
	Create(context.Context, *domain.SalesOrder) error
	Get(context.Context, uuid.UUID) (*domain.SalesOrder, error)
	Update(context.Context, *domain.SalesOrder) error
}

type CreateInput struct {
	Order                *domain.SalesOrder
	MaximumDiscountPct   decimal.Decimal
	RequiresCreditReview bool
	RequestedBy          uuid.UUID
}

type PricingResult struct {
	Subtotal      decimal.Decimal
	DiscountTotal decimal.Decimal
	TaxTotal      decimal.Decimal
	Total         decimal.Decimal
}

func CalculatePricing(lines []domain.OrderLine) (PricingResult, []domain.OrderLine, bool) {
	result := PricingResult{Subtotal: decimal.Zero, DiscountTotal: decimal.Zero, TaxTotal: decimal.Zero}
	requiresDiscountApproval := false
	calculated := append([]domain.OrderLine(nil), lines...)

	for i := range calculated {
		line := &calculated[i]
		base := line.OrderedQuantity.Mul(line.UnitPrice).Round(4)
		discount := base.Mul(line.LineDiscountPct).Div(decimal.NewFromInt(100)).Round(4)
		taxable := base.Sub(discount).Round(4)
		tax := taxable.Mul(line.TaxRate).Div(decimal.NewFromInt(100)).Round(4)
		line.NetAmount = taxable
		result.Subtotal = result.Subtotal.Add(base)
		result.DiscountTotal = result.DiscountTotal.Add(discount)
		result.TaxTotal = result.TaxTotal.Add(tax)
	}
	result.Total = result.Subtotal.Sub(result.DiscountTotal).Add(result.TaxTotal).Round(4)

	return result, calculated, requiresDiscountApproval
}

func (i CreateInput) Prepare() (*domain.SalesOrder, error) {
	created, err := domain.NewSalesOrder(
		i.Order.ID,
		i.Order.TenantID,
		i.Order.CompanyID,
		i.Order.CustomerID,
		i.Order.OrderNumber,
		i.Order.Currency,
		i.Order.InvoicingPolicy,
		i.Order.Lines,
	)
	if err != nil {
		return nil, err
	}

	pricing, lines, _ := CalculatePricing(created.Lines)
	created.Lines = lines
	created.Subtotal = pricing.Subtotal
	created.DiscountTotal = pricing.DiscountTotal
	created.TaxTotal = pricing.TaxTotal
	created.Total = pricing.Total

	requiresDiscountApproval := false
	for _, line := range created.Lines {
		if line.LineDiscountPct.GreaterThan(i.MaximumDiscountPct) {
			requiresDiscountApproval = true
			break
		}
	}
	if requiresDiscountApproval {
		if err := created.RequestApproval("DISCOUNT", i.RequestedBy); err != nil {
			return nil, err
		}
	}
	if i.RequiresCreditReview {
		if err := created.RequestApproval("CREDIT", i.RequestedBy); err != nil {
			return nil, err
		}
	}
	return created, nil
}
