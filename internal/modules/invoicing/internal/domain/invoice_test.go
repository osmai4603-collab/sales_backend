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

func TestEligibilityAggregatesRepeatedOrderLineReferences(t *testing.T) {
	orderLineID := uuid.New()
	lines := []InvoiceLine{
		{OrderLineID: orderLineID, Quantity: decimal.NewFromInt(6)},
		{OrderLineID: orderLineID, Quantity: decimal.NewFromInt(6)},
	}

	err := CheckEligibility("ORDERED",
		map[uuid.UUID]decimal.Decimal{orderLineID: decimal.NewFromInt(10)},
		nil,
		map[uuid.UUID]decimal.Decimal{orderLineID: decimal.Zero},
		lines)
	if err != ErrExceedsOrderedQuantity {
		t.Fatalf("expected duplicate order-line quantities to be rejected, got %v", err)
	}
}

func TestInvoiceRequiresPositiveLinesAndOrderedEligibilitySubtractsPriorInvoices(t *testing.T) {
	if _, err := NewSalesInvoice(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), "I-2", "USD", uuid.New(),
		nil, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero); err != ErrInvalidInvoiceLines {
		t.Fatalf("expected empty invoice to be rejected, got %v", err)
	}
	if _, err := NewSalesInvoice(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New(), "I-zero", "USD", uuid.New(),
		[]InvoiceLine{{Quantity: decimal.Zero}}, decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero); err != ErrInvalidInvoiceLines {
		t.Fatalf("expected non-positive invoice line to be rejected, got %v", err)
	}
	lineID := uuid.New()
	err := CheckEligibility("ORDERED",
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(10)},
		nil,
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(4)},
		[]InvoiceLine{{OrderLineID: lineID, Quantity: decimal.NewFromInt(7)}})
	if err != ErrExceedsOrderedQuantity {
		t.Fatalf("expected prior invoicing to reduce ordered eligibility, got %v", err)
	}
}
