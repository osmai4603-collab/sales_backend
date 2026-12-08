package domain

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"testing"
)

func TestDeliveryOverageAndStatus(t *testing.T) {
	lineID := uuid.New()
	lines := []DeliveryLine{{ID: uuid.New(), OrderLineID: lineID, Quantity: decimal.NewFromInt(11)}}
	if _, err := NewDelivery(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "D-1", "Confirmed", lines,
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(10)},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.Zero}); err != ErrOverDeliveryNotAllowed {
		t.Fatalf("expected overdelivery guard, got %v", err)
	}
	if _, err := NewDelivery(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "D-2", "Draft", nil, nil, nil); err != ErrOrderNotConfirmed {
		t.Fatalf("expected confirmed guard, got %v", err)
	}
}
