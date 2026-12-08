package fulfillment

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestConcurrentDeliveriesCannotExceedOrderQuantity(t *testing.T) {
	service := NewFulfillmentService()
	orderID, lineID := uuid.New(), uuid.New()
	var successes atomic.Int32
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			delivery := &Delivery{
				ID: uuid.New(), DeliveryNumber: uuid.NewString(),
				Lines: []DeliveryLine{{OrderLineID: lineID, Quantity: decimal.NewFromInt(6)}},
			}
			if _, err := service.RecordDelivery(context.Background(), RecordDeliveryCommand{
				OrderID: orderID, OrderStatus: "Confirmed", Delivery: delivery,
				Ordered:   map[uuid.UUID]decimal.Decimal{lineID: decimal.NewFromInt(10)},
				Delivered: map[uuid.UUID]decimal.Decimal{lineID: decimal.Zero},
			}); err == nil {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := successes.Load(); got != 1 {
		t.Fatalf("expected one of two overbooking deliveries to succeed, got %d", got)
	}
}
