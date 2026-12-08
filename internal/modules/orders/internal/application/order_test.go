package application

import (
	"testing"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/domain"
	"github.com/shopspring/decimal"
)

func TestCalculatePricing(t *testing.T) {
	lines := []domain.OrderLine{{
		ID:              uuid.New(),
		OrderedQuantity: decimal.NewFromInt(2),
		UnitPrice:       decimal.RequireFromString("10.0000"),
		LineDiscountPct: decimal.NewFromInt(10),
		TaxRate:         decimal.NewFromInt(20),
	}}

	result, calculated, requiresApproval := CalculatePricing(lines)
	if requiresApproval {
		t.Fatal("discount approval is not part of pure pricing calculation")
	}
	if !result.Subtotal.Equal(decimal.NewFromInt(20)) {
		t.Fatalf("subtotal = %s", result.Subtotal)
	}
	if !result.DiscountTotal.Equal(decimal.NewFromInt(2)) {
		t.Fatalf("discount = %s", result.DiscountTotal)
	}
	if !result.TaxTotal.Equal(decimal.RequireFromString("3.6000")) {
		t.Fatalf("tax = %s", result.TaxTotal)
	}
	if !result.Total.Equal(decimal.RequireFromString("21.6000")) {
		t.Fatalf("total = %s", result.Total)
	}
	if !calculated[0].NetAmount.Equal(decimal.NewFromInt(18)) {
		t.Fatalf("net amount = %s", calculated[0].NetAmount)
	}
}
