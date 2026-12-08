package domain

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"testing"
)

func TestPaymentIdempotencyAmountAndAllocation(t *testing.T) {
	if _, err := NewPayment(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "PAYMENT", decimal.Zero, "USD", "key"); err != ErrInvalidPaymentAmount {
		t.Fatalf("expected positive amount guard, got %v", err)
	}
	customer, company := uuid.New(), uuid.New()
	p, err := NewPayment(uuid.New(), uuid.New(), company, customer, "PAYMENT", decimal.NewFromInt(100), "USD", "key")
	if err != nil {
		t.Fatal(err)
	}
	if err = p.Allocate(uuid.New(), uuid.New(), customer, company, "USD", "COMMERCIAL_POSTED", decimal.NewFromInt(50), decimal.NewFromInt(60)); err != ErrExceedsInvoiceBalance {
		t.Fatalf("expected invoice balance guard, got %v", err)
	}
}
