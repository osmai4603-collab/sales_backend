package invoicing

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

func TestPostgresCreateAndPostInvoiceClosesRowsBetweenStatements(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL invoice integration tests")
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

	tenantID, companyID, creatorID, approverID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	customerID, uomID, productID := uuid.New(), uuid.New(), uuid.New()
	orderID, orderLineID, invoiceID := uuid.New(), uuid.New(), uuid.New()
	t.Cleanup(func() {
		_, _ = rawPool.Exec(ctx, `DELETE FROM credit_notes WHERE original_invoice_id=$1`, invoiceID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_invoices WHERE id=$1`, invoiceID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM sales_orders WHERE id=$1`, orderID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM products WHERE id=$1`, productID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM units_of_measure WHERE id=$1`, uomID)
		_, _ = rawPool.Exec(ctx, `DELETE FROM customers WHERE id=$1`, customerID)
	})
	for _, statement := range []struct {
		query string
		args  []any
	}{
		{`INSERT INTO customers(id,tenant_id,company_id,customer_code,customer_ref,name,default_currency) VALUES ($1,$2,$3,$4,$5,'Invoice test','USD')`, []any{customerID, tenantID, companyID, uuid.NewString(), uuid.NewString()}},
		{`INSERT INTO units_of_measure(id,tenant_id,company_id,code,name,conversion_factor) VALUES ($1,$2,$3,$4,'Each',1)`, []any{uomID, tenantID, companyID, uuid.NewString()}},
		{`INSERT INTO products(id,tenant_id,company_id,sku,item_ref,name,item_type,base_uom_id) VALUES ($1,$2,$3,$4,$5,'Invoice test','GOODS',$6)`, []any{productID, tenantID, companyID, uuid.NewString(), uuid.NewString(), uomID}},
		{`INSERT INTO sales_orders(id,tenant_id,company_id,customer_id,order_number,currency,order_status,invoicing_policy) VALUES ($1,$2,$3,$4,$5,'USD','Confirmed','ORDERED')`, []any{orderID, tenantID, companyID, customerID, uuid.NewString()}},
		{`INSERT INTO sales_order_lines(id,order_id,product_id,uom_id,ordered_quantity,unit_price,tax_code) VALUES ($1,$2,$3,$4,3,10,'')`, []any{orderLineID, orderID, productID, uomID}},
	} {
		if _, err := rawPool.Exec(ctx, statement.query, statement.args...); err != nil {
			t.Fatalf("seed invoice test: %v", err)
		}
	}

	bus := eventbus.New()
	if err := orders.RegisterEventListeners(bus); err != nil {
		t.Fatalf("register order event listeners: %v", err)
	}
	if err := bus.RegisterHandler("InvoiceCommercialPosted", func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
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
		t.Fatalf("register invoice outbox handler: %v", err)
	}
	service := NewPostgresInvoicingService(unitOfWork, bus, nil, nil, nil, nil)
	creatorContext := security.WithContext(ctx, security.AuthContext{
		UserID: creatorID, TenantID: tenantID, CompanyID: companyID, Roles: []string{"Sales Manager"}, CorrelationID: uuid.NewString(),
	})
	invoice, err := service.CreateInvoice(creatorContext, &SalesInvoice{
		ID: invoiceID, CustomerID: customerID, OrderID: orderID, InvoiceNumber: uuid.NewString(), Currency: "USD",
		Lines: []InvoiceLine{{OrderLineID: orderLineID, Quantity: decimal.NewFromInt(2)}},
	}, "ORDERED", nil, nil, nil)
	if err != nil {
		t.Fatalf("create invoice: %v", err)
	}
	if _, err := service.ApproveAndPostInvoice(creatorContext, invoice.ID, creatorID); err != ErrSegregationOfDuties {
		t.Fatalf("expected creator approval to be rejected, got %v", err)
	}
	approverContext := security.WithContext(ctx, security.AuthContext{
		UserID: approverID, TenantID: tenantID, CompanyID: companyID, Roles: []string{"Sales Manager"}, CorrelationID: uuid.NewString(),
	})
	if _, err := service.ApproveAndPostInvoice(approverContext, invoice.ID, approverID); err != nil {
		t.Fatalf("post invoice: %v", err)
	}
	var status string
	if err := rawPool.QueryRow(ctx, `SELECT commercial_status FROM sales_invoices WHERE id=$1`, invoice.ID).Scan(&status); err != nil {
		t.Fatalf("read invoice status: %v", err)
	}
	if status != "COMMERCIAL_POSTED" {
		t.Fatalf("expected posted invoice, got %q", status)
	}
	var snapshot []byte
	if err := rawPool.QueryRow(ctx, `SELECT posted_snapshot FROM sales_invoices WHERE id=$1`, invoice.ID).Scan(&snapshot); err != nil {
		t.Fatalf("read posted invoice snapshot: %v", err)
	}
	if len(snapshot) == 0 {
		t.Fatal("expected a posted invoice snapshot")
	}
	var outboxPayload []byte
	if err := rawPool.QueryRow(ctx, `
		SELECT payload FROM integration_outbox
		WHERE tenant_id=$1 AND company_id=$2 AND event_type='InvoiceCommercialPosted'
		  AND payload ->> 'invoice_id' = $3::text
		ORDER BY created_at DESC LIMIT 1`,
		tenantID, companyID, invoice.ID.String()).Scan(&outboxPayload); err != nil {
		t.Fatalf("read invoice outbox payload: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `UPDATE products SET tax_code='NEW-TAX' WHERE id=$1`, productID); err != nil {
		t.Fatalf("change product accounting mapping: %v", err)
	}
	if _, err := rawPool.Exec(ctx, `UPDATE sales_order_lines SET tax_code='NEW-TAX',tax_rate=99 WHERE id=$1`, orderLineID); err != nil {
		t.Fatalf("change order line mapping: %v", err)
	}
	var snapshotAfter []byte
	if err := rawPool.QueryRow(ctx, `SELECT posted_snapshot FROM sales_invoices WHERE id=$1`, invoice.ID).Scan(&snapshotAfter); err != nil {
		t.Fatalf("read snapshot after mapping change: %v", err)
	}
	var outboxPayloadAfter []byte
	if err := rawPool.QueryRow(ctx, `
		SELECT payload FROM integration_outbox
		WHERE tenant_id=$1 AND company_id=$2 AND event_type='InvoiceCommercialPosted'
		  AND payload ->> 'invoice_id' = $3::text
		ORDER BY created_at DESC LIMIT 1`,
		tenantID, companyID, invoice.ID.String()).Scan(&outboxPayloadAfter); err != nil {
		t.Fatalf("read outbox payload after mapping change: %v", err)
	}
	if !bytes.Equal(snapshot, snapshotAfter) {
		t.Fatal("posted invoice snapshot changed after accounting mapping change")
	}
	if !bytes.Equal(outboxPayload, outboxPayloadAfter) {
		t.Fatal("InvoiceCommercialPosted outbox payload changed after accounting mapping change")
	}
	if _, err := service.ApproveAndPostInvoice(approverContext, invoice.ID, approverID); err != ErrInvoiceImmutable {
		t.Fatalf("expected posted invoice to remain immutable, got %v", err)
	}
	var invoiced decimal.Decimal
	if err := rawPool.QueryRow(ctx, `SELECT invoiced_quantity FROM sales_order_lines WHERE id=$1`, orderLineID).Scan(&invoiced); err != nil {
		t.Fatalf("read invoiced quantity: %v", err)
	}
	if !invoiced.Equal(decimal.NewFromInt(2)) {
		t.Fatalf("expected 2 invoiced units, got %s", invoiced)
	}
	if _, err := service.IssueCreditNote(approverContext, &CreditNote{
		CustomerID: customerID, OriginalInvoiceID: uuid.New(), CreditNoteNumber: uuid.NewString(),
		Currency: "USD", Total: decimal.NewFromInt(1),
		Lines: []InvoiceAdjustmentLine{{InvoiceLineID: invoice.Lines[0].ID, Quantity: decimal.NewFromInt(1)}},
	}, nil); err != ErrMissingOriginalInvoice {
		t.Fatalf("expected missing original invoice to be rejected, got %v", err)
	}
	if _, err := service.IssueCreditNote(approverContext, &CreditNote{
		CustomerID: uuid.New(), OriginalInvoiceID: invoice.ID, CreditNoteNumber: uuid.NewString(),
		Currency: "USD", Total: decimal.NewFromInt(1),
		Lines: []InvoiceAdjustmentLine{{InvoiceLineID: invoice.Lines[0].ID, Quantity: decimal.NewFromInt(1)}},
	}, nil); err != ErrMissingOriginalInvoice {
		t.Fatalf("expected mismatched customer to be rejected, got %v", err)
	}
	var persistedCustomer, persistedCompany, persistedCurrency, persistedStatus string
	if err := rawPool.QueryRow(ctx, `SELECT customer_id::text,company_id::text,currency,commercial_status FROM sales_invoices WHERE id=$1`, invoice.ID).
		Scan(&persistedCustomer, &persistedCompany, &persistedCurrency, &persistedStatus); err != nil {
		t.Fatalf("read invoice before credit note: %v", err)
	}
	if persistedCustomer != customerID.String() || persistedCompany != companyID.String() || persistedCurrency != "USD" || persistedStatus != "COMMERCIAL_POSTED" {
		t.Fatalf("unexpected invoice target before credit note: %s/%s/%q/%q", persistedCustomer, persistedCompany, persistedCurrency, persistedStatus)
	}
	creditNote, err := service.IssueCreditNote(approverContext, &CreditNote{
		CustomerID: customerID, OriginalInvoiceID: invoice.ID, CreditNoteNumber: uuid.NewString(),
		Currency: "USD", Total: decimal.NewFromInt(10),
		Lines: []InvoiceAdjustmentLine{{InvoiceLineID: invoice.Lines[0].ID, Quantity: decimal.NewFromInt(1)}},
	}, nil)
	if err != nil {
		t.Fatalf("issue valid credit note: %v", err)
	}
	var persistedLines int
	if err := rawPool.QueryRow(ctx, `SELECT count(*) FROM credit_note_lines WHERE credit_note_id=$1`, creditNote.ID).Scan(&persistedLines); err != nil {
		t.Fatalf("read persisted credit note lines: %v", err)
	}
	if persistedLines != 1 {
		t.Fatalf("expected one persisted credit note line, got %d", persistedLines)
	}
	if _, err := service.IssueCreditNote(approverContext, &CreditNote{
		CustomerID: customerID, OriginalInvoiceID: invoice.ID, CreditNoteNumber: uuid.NewString(),
		Currency: "USD", Total: decimal.NewFromInt(20),
		Lines: []InvoiceAdjustmentLine{{InvoiceLineID: invoice.Lines[0].ID, Quantity: decimal.NewFromInt(2)}},
	}, nil); err != ErrCreditExceedsInvoice {
		t.Fatalf("expected cumulative credit limit to be enforced, got %v", err)
	}
}
