package orders

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMultipleAllocationsMarkOrderPaid(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for PostgreSQL payment aggregation tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)
	for _, statement := range []string{
		`CREATE TEMP TABLE sales_orders (id uuid PRIMARY KEY, tenant_id uuid, company_id uuid, payment_status text, version integer DEFAULT 1, updated_at timestamptz)`,
		`CREATE TEMP TABLE sales_invoices (id uuid PRIMARY KEY, tenant_id uuid, company_id uuid, order_id uuid, total numeric, commercial_status text)`,
		`CREATE TEMP TABLE payment_allocations (invoice_id uuid, allocated_amount numeric)`,
	} {
		if _, err := tx.Exec(ctx, statement); err != nil {
			t.Fatalf("create temporary test table: %v", err)
		}
	}

	orderID, invoiceID, tenantID, companyID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	if _, err := tx.Exec(ctx, `INSERT INTO sales_orders(id,tenant_id,company_id,payment_status) VALUES ($1,$2,$3,'Unpaid')`, orderID, tenantID, companyID); err != nil {
		t.Fatalf("insert order: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO sales_invoices(id,tenant_id,company_id,order_id,total,commercial_status) VALUES ($1,$2,$3,$4,100,'COMMERCIAL_POSTED')`, invoiceID, tenantID, companyID, orderID); err != nil {
		t.Fatalf("insert invoice: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payment_allocations(invoice_id,allocated_amount) VALUES ($1,40),($1,60)`, invoiceID); err != nil {
		t.Fatalf("insert allocations: %v", err)
	}
	if _, err := tx.Exec(ctx, updateOrderPaymentStatusSQL, invoiceID, tenantID, companyID); err != nil {
		t.Fatalf("update order payment status: %v", err)
	}

	var status string
	if err := tx.QueryRow(ctx, `SELECT payment_status FROM sales_orders WHERE id=$1`, orderID).Scan(&status); err != nil {
		t.Fatalf("read order payment status: %v", err)
	}
	if status != "Paid" {
		t.Fatalf("expected two allocations totaling 100 to mark the order Paid, got %q", status)
	}
}
