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

func TestPaymentAllocationAndRefundLimits(t *testing.T) {
	customerID, companyID := uuid.New(), uuid.New()
	payment, err := NewPayment(uuid.New(), uuid.New(), companyID, customerID, "PAYMENT", decimal.NewFromInt(100), "USD", "key-2")
	if err != nil {
		t.Fatal(err)
	}
	if err := payment.Allocate(uuid.New(), uuid.New(), customerID, companyID, "USD", "DRAFT", decimal.NewFromInt(100), decimal.NewFromInt(10)); err != ErrInvalidAllocationTarget {
		t.Fatalf("expected non-posted invoice to be rejected, got %v", err)
	}
	if err := payment.Allocate(uuid.New(), uuid.New(), uuid.New(), companyID, "USD", "COMMERCIAL_POSTED", decimal.NewFromInt(100), decimal.NewFromInt(10)); err != ErrInvalidAllocationTarget {
		t.Fatalf("expected different customer to be rejected, got %v", err)
	}
	if err := payment.Allocate(uuid.New(), uuid.New(), customerID, uuid.New(), "USD", "COMMERCIAL_POSTED", decimal.NewFromInt(100), decimal.NewFromInt(10)); err != ErrInvalidAllocationTarget {
		t.Fatalf("expected different company to be rejected, got %v", err)
	}
	if err := payment.Allocate(uuid.New(), uuid.New(), customerID, companyID, "EUR", "COMMERCIAL_POSTED", decimal.NewFromInt(100), decimal.NewFromInt(10)); err != ErrInvalidAllocationTarget {
		t.Fatalf("expected different currency to be rejected, got %v", err)
	}
	if err := payment.Allocate(uuid.New(), uuid.New(), customerID, companyID, "USD", "COMMERCIAL_POSTED", decimal.NewFromInt(100), decimal.NewFromInt(60)); err != nil {
		t.Fatal(err)
	}
	if err := payment.Allocate(uuid.New(), uuid.New(), customerID, companyID, "USD", "COMMERCIAL_POSTED", decimal.NewFromInt(100), decimal.NewFromInt(50)); err != ErrExceedsPaymentAmount {
		t.Fatalf("expected payment total guard, got %v", err)
	}
	if _, err := NewPayment(uuid.New(), uuid.New(), companyID, customerID, "ADVANCE", decimal.NewFromInt(25), "USD", "advance-key"); err != nil {
		t.Fatalf("expected unallocated advance payment to be accepted, got %v", err)
	}
	if _, err := NewRefund(uuid.New(), uuid.New(), companyID, customerID, uuid.New(), uuid.Nil, decimal.NewFromInt(11), decimal.NewFromInt(10)); err != ErrExceedsRefundableBalance {
		t.Fatalf("expected refund balance guard, got %v", err)
	}
}
