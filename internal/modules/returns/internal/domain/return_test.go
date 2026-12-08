package domain

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"testing"
)

func TestReturnStateMachineAndQuantity(t *testing.T) {
	lineID := uuid.New()
	line := ReturnLine{ID: uuid.New(), InvoiceLineID: lineID, Quantity: decimal.NewFromInt(11)}
	if _, err := NewSalesReturn(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.Nil, "R-1", "Damaged", []ReturnLine{line},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(10)},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.Zero}); err != ErrExceedsReturnableQuantity {
		t.Fatalf("expected quantity guard, got %v", err)
	}
	r := &SalesReturn{Status: "Requested"}
	if err := r.Approve(); err != nil {
		t.Fatal(err)
	}
	if err := r.Complete(); err != ErrInvalidReturnTransition {
		t.Fatalf("expected mandatory inspection, got %v", err)
	}
	if err := r.Inspect(); err != nil {
		t.Fatal(err)
	}
	if err := r.Complete(); err != nil {
		t.Fatal(err)
	}
	if r.Status != "Completed" {
		t.Fatalf("expected Completed status, got %q", r.Status)
	}
}

func TestReturnRequiresSourceReferenceAndCompletesThroughInspection(t *testing.T) {
	line := ReturnLine{ID: uuid.New(), InvoiceLineID: uuid.New(), Quantity: decimal.NewFromInt(1)}
	if _, err := NewSalesReturn(uuid.New(), uuid.New(), uuid.New(), uuid.Nil, uuid.Nil, "R-3", "Damaged",
		[]ReturnLine{line}, nil, nil); err != ErrMissingReturnReference {
		t.Fatalf("expected missing source reference to be rejected, got %v", err)
	}
	if _, err := NewSalesReturn(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.Nil, "R-4", "",
		[]ReturnLine{line}, map[uuid.UUID]decimal.Decimal{line.InvoiceLineID: decimal.NewFromInt(1)}, nil); err != ErrMissingReturnReference {
		t.Fatalf("expected missing return reason to be rejected, got %v", err)
	}
}

func TestReturnAggregatesRepeatedInvoiceLineReferences(t *testing.T) {
	invoiceLineID := uuid.New()
	lines := []ReturnLine{
		{InvoiceLineID: invoiceLineID, Quantity: decimal.NewFromInt(6)},
		{InvoiceLineID: invoiceLineID, Quantity: decimal.NewFromInt(6)},
	}

	_, err := NewSalesReturn(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.Nil, "R-2", "Damaged", lines,
		map[uuid.UUID]decimal.Decimal{invoiceLineID: decimal.NewFromInt(10)},
		map[uuid.UUID]decimal.Decimal{invoiceLineID: decimal.Zero})
	if err != ErrExceedsReturnableQuantity {
		t.Fatalf("expected duplicate invoice-line quantities to be rejected, got %v", err)
	}
	_, err = NewSalesReturn(uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.Nil, "R-5", "Damaged",
		[]ReturnLine{{InvoiceLineID: invoiceLineID, Quantity: decimal.NewFromInt(6)}},
		map[uuid.UUID]decimal.Decimal{invoiceLineID: decimal.NewFromInt(10)},
		map[uuid.UUID]decimal.Decimal{invoiceLineID: decimal.NewFromInt(5)})
	if err != ErrExceedsReturnableQuantity {
		t.Fatalf("expected prior returns to reduce returnable quantity, got %v", err)
	}
}
