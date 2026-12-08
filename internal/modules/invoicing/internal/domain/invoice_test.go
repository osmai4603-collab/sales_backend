package domain

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"testing"
)

func TestInvoiceTotalsAndDeliveredEligibility(t *testing.T) {
	lineID := uuid.New()
	line := InvoiceLine{ID: uuid.New(), OrderLineID: lineID, Quantity: decimal.NewFromInt(50), UnitPrice: decimal.NewFromInt(1), NetAmount: decimal.NewFromInt(50)}
	if _, err := NewSalesInvoice(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), "I-1", "USD", uuid.New(), []InvoiceLine{line}, decimal.NewFromInt(50), decimal.Zero, decimal.NewFromInt(5), decimal.NewFromInt(54)); err != ErrInvalidInvoiceTotals {
		t.Fatalf("expected totals error, got %v", err)
	}
	err := CheckEligibility("DELIVERED",
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(100)},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(40)},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.Zero},
		[]InvoiceLine{line})
	if err != ErrExceedsDeliveredQuantity {
		t.Fatalf("expected delivered quantity guard, got %v", err)
	}
}
