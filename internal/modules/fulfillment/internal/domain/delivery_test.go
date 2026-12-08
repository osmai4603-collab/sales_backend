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
	if _, err := NewDelivery(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "D-zero", "Confirmed",
		[]DeliveryLine{{ID: uuid.New(), OrderLineID: lineID, Quantity: decimal.Zero}},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(10)},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.Zero}); err != ErrOverDeliveryNotAllowed {
		t.Fatalf("expected zero delivery quantity to be rejected, got %v", err)
	}
}

func TestPartialDeliveryIsAllowedWithinRemainingQuantity(t *testing.T) {
	lineID := uuid.New()
	delivery, err := NewDelivery(uuid.New(), uuid.New(), uuid.New(), uuid.New(), "D-3", "Confirmed",
		[]DeliveryLine{{ID: uuid.New(), OrderLineID: lineID, Quantity: decimal.NewFromInt(4)}},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(10)},
		map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(3)})
	if err != nil {
		t.Fatalf("expected valid partial delivery, got %v", err)
	}
	if delivery.Status != "Recorded" || len(delivery.Lines) != 1 {
		t.Fatalf("expected recorded partial delivery, got %#v", delivery)
	}
}
