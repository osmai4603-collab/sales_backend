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
}
