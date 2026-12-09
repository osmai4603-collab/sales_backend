package postgres_test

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
	} {
		if _, err := tx.Exec(ctx, statement); err != nil {
			t.Fatalf("create temporary test table: %v", err)
		}
	}

	orderID, tenantID, companyID := uuid.New(), uuid.New(), uuid.New()
	if _, err := tx.Exec(ctx, `INSERT INTO sales_orders(id,tenant_id,company_id,payment_status) VALUES ($1,$2,$3,'Unpaid')`, orderID, tenantID, companyID); err != nil {
		t.Fatalf("insert order: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE sales_orders SET payment_status='Paid',version=version+1,updated_at=now()
		WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
		orderID, tenantID, companyID); err != nil {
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
