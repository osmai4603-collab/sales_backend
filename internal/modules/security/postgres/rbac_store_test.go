package postgres_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	securitypostgres "github.com/osmai4603-collab/sales_backend/internal/modules/security/postgres"
	httpmiddleware "github.com/osmai4603-collab/sales_backend/internal/transport/httpapi/middleware"
)

type fakeRows struct {
	rows  [][]any
	index int
}

func (r *fakeRows) Close()                                       {}
func (r *fakeRows) Err() error                                   { return nil }
func (r *fakeRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (r *fakeRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (r *fakeRows) Next() bool                                   { r.index++; return r.index <= len(r.rows) }
func (r *fakeRows) Values() ([]any, error)                       { return r.rows[r.index-1], nil }
func (r *fakeRows) RawValues() [][]byte                          { return nil }
func (r *fakeRows) Conn() *pgx.Conn                              { return nil }
func (r *fakeRows) TypeMap() *pgtype.Map                         { return nil }
func (r *fakeRows) Scan(dest ...any) error {
	row := r.rows[r.index-1]
	*(dest[0].(*string)) = row[0].(string)
	*(dest[1].(*string)) = row[1].(string)
	return nil
}

type fakeQueryer struct {
	rows pgx.Rows
}

func (q fakeQueryer) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return q.rows, nil
}

func (q fakeQueryer) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func TestPostgresRBACPermissionsEnforcedByAuthorizationMiddleware(t *testing.T) {
	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()
	resolver := securitypostgres.NewPermissionResolver(fakeQueryer{rows: &fakeRows{rows: [][]any{
		{"Sales Auditor", "sales.read"},
		{"Sales Manager", "sales.create"},
		{"Sales Manager", "sales.read"},
	}}})
	authorizer := security.NewAuthorizerWithResolver(resolver)

	handler := httpmiddleware.Authorization(authorizer, "sales.create", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	req = req.WithContext(security.WithContext(req.Context(), security.AuthContext{
		UserID: userID, TenantID: tenantID, CompanyID: companyID,
		Roles: []string{"Sales Auditor", "Sales Manager"},
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("DB-backed permission union should pass, got status %d", rec.Code)
	}
}

type recordingExecQueryer struct {
	queries      []string
	rowsAffected int64
}

func (q *recordingExecQueryer) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return &fakeRows{}, nil
}

func (q *recordingExecQueryer) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	q.queries = append(q.queries, sql)
	return pgconn.NewCommandTag(fmt.Sprintf("INSERT 0 %d", q.rowsAffected)), nil
}

func TestBootstrapAdminValidationAndIdempotency(t *testing.T) {
	ctx := context.Background()
	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()

	if _, err := securitypostgres.BootstrapAdmin(ctx, nil, tenantID, companyID, userID, "admin", "hash"); err == nil {
		t.Fatal("expected error when queryer is nil")
	}
	if _, err := securitypostgres.BootstrapAdmin(ctx, &recordingExecQueryer{}, uuid.Nil, companyID, userID, "admin", "hash"); err == nil {
		t.Fatal("expected error when tenant_id is nil")
	}
	if _, err := securitypostgres.BootstrapAdmin(ctx, &recordingExecQueryer{}, tenantID, companyID, userID, "", "hash"); err == nil {
		t.Fatal("expected error when username is empty")
	}

	recorder := &recordingExecQueryer{rowsAffected: 1}
	created, err := securitypostgres.BootstrapAdmin(ctx, recorder, tenantID, companyID, userID, "admin", "hash")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !created {
		t.Fatal("expected created=true when 1 row affected")
	}
	if len(recorder.queries) != 3 {
		t.Fatalf("expected 3 SQL statements (seed + upsert user + assign role), got %d", len(recorder.queries))
	}

	recorder.rowsAffected = 0
	created, err = securitypostgres.BootstrapAdmin(ctx, recorder, tenantID, companyID, userID, "admin", "hash")
	if err != nil {
		t.Fatalf("unexpected error on idempotent re-run: %v", err)
	}
	if created {
		t.Fatal("expected created=false when assignment already exists")
	}
}
