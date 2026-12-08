package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestQuotationLifecycleAndExpiry(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	line := QuotationLine{ID: uuid.New(), ProductID: uuid.New(), UOMID: uuid.New(), Quantity: decimal.NewFromInt(1), UnitPrice: decimal.NewFromInt(10)}
	q, err := NewQuotation(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "Q-1", "USD", now, now.AddDate(0, 1, 0), []QuotationLine{line})
	if err != nil {
		t.Fatal(err)
	}
	if err := q.Send(now); err != nil {
		t.Fatal(err)
	}
	if err := q.Confirm(now); err != nil {
		t.Fatal(err)
	}
	if err := q.Convert(uuid.New(), now); err != nil {
		t.Fatal(err)
	}
	if err := q.Convert(uuid.New(), now); err != ErrQuotationAlreadyConverted {
		t.Fatalf("expected already converted, got %v", err)
	}

	expired, err := NewQuotation(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "Q-2", "USD", now, now, []QuotationLine{line})
	if err != nil {
		t.Fatal(err)
	}
	if err := expired.Confirm(now.Add(time.Second)); err != ErrQuotationExpired {
		t.Fatalf("expected expired, got %v", err)
	}
}
