package audit

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type recordingTx struct {
	sql  []string
	args []any
}

func (tx *recordingTx) Exec(_ context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	tx.sql = append(tx.sql, sql)
	tx.args = append(tx.args, arguments...)
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

func (tx *recordingTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

var _ db.Tx = (*recordingTx)(nil)

func TestRedactSensitiveFields(t *testing.T) {
	payload := map[string]any{
		"password": "secret",
		"profile": map[string]any{
			"api_key": "key",
			"name":    "Acme",
		},
		"tokens": []any{map[string]any{"token": "abc"}},
	}
	redacted := RedactSensitiveFields(payload).(map[string]any)
	if redacted["password"] != "[REDACTED]" {
		t.Fatal("password was not redacted")
	}
	profile := redacted["profile"].(map[string]any)
	if profile["api_key"] != "[REDACTED]" || profile["name"] != "Acme" {
		t.Fatal("nested sensitive fields were not redacted correctly")
	}
	tokens := redacted["tokens"].([]any)
	if tokens[0].(map[string]any)["token"] != "[REDACTED]" {
		t.Fatal("sensitive array field was not redacted")
	}
}

func TestAuditEntryRequiresBeforeAndAfterForSensitiveChanges(t *testing.T) {
	recorder := NewPostgresRecorder(nil)
	tx := &recordingTx{}
	entry := AuditEntry{
		TenantID: uuid.New(), CompanyID: uuid.New(), ActorID: uuid.New(),
		Action: "update_customer_status", AggregateType: "customer",
		AggregateID: uuid.New(), CorrelationID: "corr-1", OccurredAt: time.Now(),
	}
	if err := recorder.Record(t.Context(), tx, entry); err == nil {
		t.Fatal("missing before/after state should be rejected")
	}
	entry.BeforeState = map[string]any{"status": "active"}
	entry.AfterState = map[string]any{"status": "blocked"}
	if err := recorder.Record(t.Context(), tx, entry); err != nil {
		t.Fatalf("valid sensitive change rejected: %v", err)
	}
}

func TestQueryAuditTrailRequiresAuthorizedRole(t *testing.T) {
	recorder := NewPostgresRecorder(nil)
	filter := AuditFilter{
		TenantID: uuid.New(), CompanyID: uuid.New(), ViewerRoles: []string{"Cashier"},
	}
	if _, err := recorder.QueryAuditTrail(t.Context(), filter); err != ErrAuditAccessDenied {
		t.Fatalf("unauthorized audit query should be denied, got %v", err)
	}
	filter.ViewerRoles = []string{"Sales Auditor"}
	if _, err := recorder.QueryAuditTrail(t.Context(), filter); err == nil {
		t.Fatal("authorized query unexpectedly succeeded without a pool")
	}
}
