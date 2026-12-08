package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAppendOnlyAuditTablesWhenPostgresIsAvailable(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Fatal("DATABASE_URL is required for PostgreSQL integration tests")
	}
	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		t.Fatalf("connect to postgres: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	auditID := uuid.New()
	tenantID := uuid.New()
	companyID := uuid.New()
	actorID := uuid.New()
	aggregateID := uuid.New()
	if _, err := tx.Exec(ctx, `SELECT seed_standard_security_roles($1,$2)`, tenantID, companyID); err != nil {
		t.Fatalf("seed standard roles: %v", err)
	}
	var roleCount int
	if err := tx.QueryRow(ctx,
		`SELECT count(*) FROM roles WHERE tenant_id=$1 AND company_id=$2`,
		tenantID, companyID,
	).Scan(&roleCount); err != nil {
		t.Fatalf("count standard roles: %v", err)
	}
	if roleCount != 7 {
		t.Fatalf("expected 7 standard roles, got %d", roleCount)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs
		(id, tenant_id, company_id, actor_id, action, aggregate_type, aggregate_id, correlation_id)
		VALUES ($1,$2,$3,$4,'test','test',$5,$6)`,
		auditID, tenantID, companyID, actorID, aggregateID, "integration-test"); err != nil {
		t.Fatalf("insert audit log: %v", err)
	}
	if _, err := tx.Exec(ctx, `SAVEPOINT audit_update`); err != nil {
		t.Fatalf("create audit update savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE audit_logs SET action='changed' WHERE id=$1`, auditID); err == nil {
		t.Fatal("UPDATE audit_logs unexpectedly succeeded")
	}
	_, _ = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT audit_update`)
	_, _ = tx.Exec(ctx, `RELEASE SAVEPOINT audit_update`)
	if _, err := tx.Exec(ctx, `SAVEPOINT audit_delete`); err != nil {
		t.Fatalf("create audit delete savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM audit_logs WHERE id=$1`, auditID); err == nil {
		t.Fatal("DELETE audit_logs unexpectedly succeeded")
	}
	_, _ = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT audit_delete`)
	_, _ = tx.Exec(ctx, `RELEASE SAVEPOINT audit_delete`)

	transitionID := uuid.New()
	if _, err := tx.Exec(ctx, `
		INSERT INTO document_state_transitions
		(id, tenant_id, company_id, aggregate_type, aggregate_id, from_status, to_status, actor_id, correlation_id)
		VALUES ($1,$2,$3,'invoice',$4,'draft','approved',$5,$6)`,
		transitionID, tenantID, companyID, aggregateID, actorID, "integration-test"); err != nil {
		t.Fatalf("insert state transition: %v", err)
	}
	if _, err := tx.Exec(ctx, `SAVEPOINT transition_update`); err != nil {
		t.Fatalf("create transition update savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE document_state_transitions SET reason='changed' WHERE id=$1`, transitionID); err == nil {
		t.Fatal("UPDATE document_state_transitions unexpectedly succeeded")
	}
	_, _ = tx.Exec(ctx, `ROLLBACK TO SAVEPOINT transition_update`)
	_, _ = tx.Exec(ctx, `RELEASE SAVEPOINT transition_update`)
	if _, err := tx.Exec(ctx, `SAVEPOINT transition_delete`); err != nil {
		t.Fatalf("create transition delete savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM document_state_transitions WHERE id=$1`, transitionID); err == nil {
		t.Fatal("DELETE document_state_transitions unexpectedly succeeded")
	}
}
