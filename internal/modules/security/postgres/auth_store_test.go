package postgres_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	securitypostgres "github.com/osmai4603-collab/sales_backend/internal/modules/security/postgres"
)

type authRows struct {
	rows  [][]any
	index int
}

func (r *authRows) Close()                                       {}
func (r *authRows) Err() error                                   { return nil }
func (r *authRows) CommandTag() pgconn.CommandTag                { return pgconn.CommandTag{} }
func (r *authRows) FieldDescriptions() []pgconn.FieldDescription { return nil }
func (r *authRows) Next() bool                                   { r.index++; return r.index <= len(r.rows) }
func (r *authRows) Values() ([]any, error)                       { return r.rows[r.index-1], nil }
func (r *authRows) RawValues() [][]byte                          { return nil }
func (r *authRows) Conn() *pgx.Conn                              { return nil }
func (r *authRows) TypeMap() *pgtype.Map                         { return nil }
func (r *authRows) Scan(dest ...any) error {
	row := r.rows[r.index-1]
	for i := range dest {
		switch d := dest[i].(type) {
		case *uuid.UUID:
			*d = row[i].(uuid.UUID)
		case **uuid.UUID:
			if row[i] == nil {
				*d = nil
			} else {
				v := row[i].(uuid.UUID)
				*d = &v
			}
		case *string:
			*d = row[i].(string)
		default:
			panic("unsupported scan type")
		}
	}
	return nil
}

type authQueryer struct {
	userRows  pgx.Rows
	roleRows  pgx.Rows
	roleQuery bool
}

func (q *authQueryer) Query(_ context.Context, sql string, _ ...any) (pgx.Rows, error) {
	if strings.Contains(sql, "FROM auth_users") {
		return q.userRows, nil
	}
	q.roleQuery = true
	return q.roleRows, nil
}
func (q *authQueryer) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}


func TestAuthServiceAuthenticateSuccess(t *testing.T) {
	hash, err := security.HashPassword("admin123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()
	q := &authQueryer{
		userRows: &authRows{rows: [][]any{{userID, tenantID, companyID, nil, "admin", hash}}},
		roleRows: &fakeRows{rows: [][]any{{"System Administrator", "system.admin"}}},
	}
	svc := securitypostgres.NewAuthService(q)
	user, err := svc.Authenticate(context.Background(), "admin", "admin123")
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if user.ID != userID || user.TenantID != tenantID || user.CompanyID != companyID || user.Username != "admin" {
		t.Fatalf("unexpected user: %+v", user)
	}
	if len(user.Roles) != 1 || user.Roles[0] != "System Administrator" {
		t.Fatalf("unexpected roles: %#v", user.Roles)
	}
	if !q.roleQuery {
		t.Fatal("expected role lookup query")
	}
}

func TestAuthServiceAuthenticateRejectsBadCredentials(t *testing.T) {
	hash, err := security.HashPassword("admin123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()
	q := &authQueryer{
		userRows: &authRows{rows: [][]any{{userID, tenantID, companyID, nil, "admin", hash}}},
		roleRows: &fakeRows{},
	}
	svc := securitypostgres.NewAuthService(q)
	_, err = svc.Authenticate(context.Background(), "admin", "wrong")
	if err != security.ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}

	q2 := &authQueryer{userRows: &authRows{}, roleRows: &fakeRows{}}
	_, err = securitypostgres.NewAuthService(q2).Authenticate(context.Background(), "missing", "admin123")
	if err != security.ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized for missing user, got %v", err)
	}
}
