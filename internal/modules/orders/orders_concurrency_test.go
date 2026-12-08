package orders

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestConcurrentConfirmHasSingleWinner(t *testing.T) {
	service := NewOrderService()
	order, err := service.CreateOrder(context.Background(), &SalesOrder{
		ID: uuid.New(), CustomerID: uuid.New(), OrderNumber: "O-1", Currency: "USD", InvoicingPolicy: Ordered,
		Lines: []OrderLine{{ID: uuid.New(), OrderedQuantity: decimal.NewFromInt(1)}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var winners atomic.Int32
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := service.ConfirmOrder(context.Background(), order.ID); err == nil {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := winners.Load(); got != 1 {
		t.Fatalf("expected one successful concurrent confirmation, got %d", got)
	}
}
