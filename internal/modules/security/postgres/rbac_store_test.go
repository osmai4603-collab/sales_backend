package postgres_test

import (
	"context"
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
	security.SetDefaultAuthorizerResolver(resolver)
	t.Cleanup(func() { security.SetDefaultAuthorizerResolver(nil) })

	handler := httpmiddleware.Authorization("sales.create", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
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
