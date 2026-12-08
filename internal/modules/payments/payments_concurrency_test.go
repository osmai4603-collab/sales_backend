package payments

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func TestConcurrentIdempotencyAndInvoiceAllocation(t *testing.T) {
	service := NewPaymentService()
	customerID, companyID := uuid.New(), uuid.New()
	var winners atomic.Int32
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := service.RecordPayment(context.Background(), &Payment{
				ID: uuid.New(), CustomerID: customerID, CompanyID: companyID, PaymentType: "PAYMENT",
				Amount: decimal.NewFromInt(100), Currency: "USD", IdempotencyKey: "one-key",
			})
			if err == nil {
				winners.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := winners.Load(); got != 12 {
		t.Fatalf("idempotent retries should return the existing payment, got %d successes", got)
	}

	var payments []*Payment
	for range 2 {
		payment, err := service.RecordPayment(context.Background(), &Payment{
			ID: uuid.New(), CustomerID: customerID, CompanyID: companyID, PaymentType: "PAYMENT",
			Amount: decimal.NewFromInt(100), Currency: "USD", IdempotencyKey: uuid.NewString(),
		})
		if err != nil {
			t.Fatal(err)
		}
		payments = append(payments, payment)
	}
	invoiceID := uuid.New()
	var allocations atomic.Int32
	for _, payment := range payments {
		wg.Add(1)
		go func(p *Payment) {
			defer wg.Done()
			_, err := service.AllocatePayment(context.Background(), p.ID, uuid.New(), invoiceID, customerID, companyID,
				"USD", "COMMERCIAL_POSTED", decimal.NewFromInt(10), decimal.NewFromInt(7))
			if err == nil {
				allocations.Add(1)
			}
		}(payment)
	}
	wg.Wait()
	if got := allocations.Load(); got != 1 {
		t.Fatalf("expected one allocation within a 10 balance, got %d", got)
	}
}
