package payments

import (
	"context"
	"encoding/json"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

func TestPostgresConcurrentAllocationsRespectInvoiceBalance(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL concurrency tests")
	}
	ctx := context.Background()
	rawPool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer rawPool.Close()
	unitOfWork, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		t.Fatalf("create unit of work: %v", err)
	}
	defer unitOfWork.Close()

	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()
	customerID, invoiceID := uuid.New(), uuid.New()
	paymentIDs := []uuid.UUID{uuid.New(), uuid.New()}
	var advanceEventID uuid.UUID
	t.Cleanup(func() {
		if advanceEventID != uuid.Nil {
			_, _ = rawPool.Exec(ctx, `DELETE FROM integration_outbox WHERE source_event_id=$1`, advanceEventID)
		}
		_, _ = rawPool.Exec(ctx, `DELETE FROM payment_allocations WHERE invoice_id=$1`, invoiceID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM payments WHERE customer_id=$1`, customerID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_invoices WHERE id=$1`, invoiceID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM customers WHERE id=$1`, customerID)
	})
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO customers(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency)
		VALUES ($1,$2,$3,$4,$5,'Payment allocation test','USD')`,
		customerID, tenantID, companyID, uuid.NewString(), uuid.NewString()); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `
		INSERT INTO sales_invoices(id,tenant_id,company_id,customer_id,invoice_number,commercial_status,accounting_status,currency,total,created_by)
		VALUES ($1,$2,$3,$4,$5,'COMMERCIAL_POSTED','PENDING','USD',10,$6)`,
		invoiceID, tenantID, companyID, customerID, uuid.NewString(), userID); err != nil {
		t.Fatalf("seed invoice: %v", err)
	}
	for _, paymentID := range paymentIDs {
		if _, err := rawPool.Exec(ctx, `
			INSERT INTO payments(id,tenant_id,company_id,customer_id,payment_type,amount,currency,idempotency_key)
			VALUES ($1,$2,$3,$4,'PAYMENT',10,'USD',$5)`,
			paymentID, tenantID, companyID, customerID, uuid.NewString()); err != nil {
			t.Fatalf("seed payment: %v", err)
		}
	}
	bus := eventbus.New()
	if err := bus.RegisterHandler("AdvanceReceived", func(_ context.Context, _ db.Tx, event eventbus.Event) error {
		advanceEventID = event.EventID
		return nil
	}); err != nil {
		t.Fatalf("register advance handler: %v", err)
	}
	if err := bus.RegisterHandler("AdvanceReceived", func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO integration_outbox
				(source_event_id,event_type,tenant_id,company_id,idempotency_key,ordering_key,payload)
			VALUES ($1,$2,$3,$4,$5,$6,$7::jsonb)`,
			event.EventID.String(), event.Type, event.TenantID, event.CompanyID,
			event.EventID.String(), event.AggregateID.String(), payload)
		return err
	}); err != nil {
		t.Fatalf("register advance outbox handler: %v", err)
	}
	service := NewPostgresPaymentService(unitOfWork, bus, nil, nil, nil)
	authContext := security.WithContext(ctx, security.AuthContext{
		UserID: userID, TenantID: tenantID, CompanyID: companyID, CorrelationID: uuid.NewString(),
	})
	var successes atomic.Int32
	var wait sync.WaitGroup
	for _, paymentID := range paymentIDs {
		wait.Add(1)
		go func(paymentID uuid.UUID) {
			defer wait.Done()
			_, err := service.AllocatePayment(authContext, paymentID, uuid.New(), invoiceID, uuid.Nil, uuid.Nil,
				"", "", decimal.Zero, decimal.NewFromInt(7))
			if err == nil {
				successes.Add(1)
			}
		}(paymentID)
	}
	wait.Wait()
	if got := successes.Load(); got != 1 {
		t.Fatalf("expected one 7-unit allocation against a 10-unit invoice, got %d", got)
	}
	var allocated decimal.Decimal
	if err := rawPool.QueryRow(ctx, `SELECT coalesce(sum(allocated_amount),0) FROM payment_allocations WHERE invoice_id=$1`, invoiceID).Scan(&allocated); err != nil {
		t.Fatalf("read allocated total: %v", err)
	}
	if !allocated.Equal(decimal.NewFromInt(7)) {
		t.Fatalf("expected 7 allocated units, got %s", allocated)
	}

	idempotencyKey := uuid.NewString()
	first, err := service.RecordPayment(authContext, &Payment{
		ID: uuid.New(), CustomerID: customerID, Amount: decimal.NewFromInt(5), Currency: "USD", IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		t.Fatalf("record first idempotent payment: %v", err)
	}
	retry, err := service.RecordPayment(authContext, &Payment{
		ID: uuid.New(), CustomerID: customerID, Amount: decimal.NewFromInt(5), Currency: "USD", IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		t.Fatalf("retry idempotent payment: %v", err)
	}
	if retry.ID != first.ID {
		t.Fatalf("expected retry to return payment %s, got %s", first.ID, retry.ID)
	}
	var persistedPayments int
	if err := rawPool.QueryRow(ctx, `
		SELECT count(*) FROM payments
		WHERE tenant_id=$1 AND company_id=$2 AND idempotency_key=$3`,
		tenantID, companyID, idempotencyKey).Scan(&persistedPayments); err != nil {
		t.Fatalf("count idempotent payments: %v", err)
	}
	if persistedPayments != 1 {
		t.Fatalf("expected one persisted payment for idempotency key, got %d", persistedPayments)
	}
	advance, err := service.RecordAdvance(authContext, &Payment{
		ID: uuid.New(), CustomerID: customerID, Amount: decimal.NewFromInt(3), Currency: "USD", IdempotencyKey: uuid.NewString(),
	})
	if err != nil {
		t.Fatalf("record advance without an invoice: %v", err)
	}
	if advance.PaymentType != "ADVANCE" || advanceEventID == uuid.Nil {
		t.Fatalf("expected persisted advance and AdvanceReceived event, got payment type %q and event %s", advance.PaymentType, advanceEventID)
	}
	var outboxEvents int
	if err := rawPool.QueryRow(ctx, `SELECT count(*) FROM integration_outbox WHERE source_event_id=$1`, advanceEventID).Scan(&outboxEvents); err != nil {
		t.Fatalf("verify advance outbox event: %v", err)
	}
	if outboxEvents != 1 {
		t.Fatalf("expected one persisted AdvanceReceived event, got %d", outboxEvents)
	}
	var accountingStatus string
	if err := rawPool.QueryRow(ctx, `SELECT accounting_status FROM sales_invoices WHERE id=$1`, invoiceID).Scan(&accountingStatus); err != nil {
		t.Fatalf("read invoice accounting status: %v", err)
	}
	if accountingStatus != "PENDING" {
		t.Fatalf("expected payment collection not to close accounting, got %q", accountingStatus)
	}
}
