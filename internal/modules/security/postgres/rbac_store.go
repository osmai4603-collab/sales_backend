package postgres

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// PermissionResolver loads role permissions from PostgreSQL tables seeded by
// migrations/0001_security_and_audit.sql.
type PermissionResolver struct {
	q Queryer
}

func NewPermissionResolver(q Queryer) *PermissionResolver {
	return &PermissionResolver{q: q}
}

// LoadUserPermissions returns the distinct roles and the union of their
// permissions for the user within the tenant/company scope.
func (r *PermissionResolver) LoadUserPermissions(ctx context.Context, tenantID, companyID, userID uuid.UUID) ([]string, map[string]bool, error) {
	const query = `
SELECT DISTINCT r.code, p.code
FROM user_role_assignments ura
JOIN roles r
  ON r.id = ura.role_id
 AND r.tenant_id = ura.tenant_id
 AND r.company_id = ura.company_id
JOIN role_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
WHERE ura.tenant_id = $1
  AND ura.company_id = $2
  AND ura.user_id = $3
ORDER BY r.code, p.code`

	rows, err := r.q.Query(ctx, query, tenantID, companyID, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("load user permissions: %w", err)
	}
	defer rows.Close()

	roleSet := map[string]struct{}{}
	permissions := map[string]bool{}
	for rows.Next() {
		var roleCode, permCode string
		if err := rows.Scan(&roleCode, &permCode); err != nil {
			return nil, nil, fmt.Errorf("scan user permission: %w", err)
		}
		roleCode = strings.TrimSpace(roleCode)
		permCode = strings.TrimSpace(permCode)
		if roleCode != "" {
			roleSet[roleCode] = struct{}{}
		}
		if permCode != "" {
			permissions[permCode] = true
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("iterate user permissions: %w", err)
	}

	roles := make([]string, 0, len(roleSet))
	for role := range roleSet {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	return roles, permissions, nil
}

type cacheEntry struct {
	roles       []string
	permissions map[string]bool
	expiresAt   time.Time
}

// CachedPermissionResolver wraps a PermissionResolver with a short TTL cache.
// It is safe for concurrent use.
type CachedPermissionResolver struct {
	inner *PermissionResolver
	ttl   time.Duration
	now   func() time.Time

	mu    sync.Mutex
	cache map[string]cacheEntry
}

func NewCachedPermissionResolver(q Queryer, ttl time.Duration) *CachedPermissionResolver {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &CachedPermissionResolver{
		inner: NewPermissionResolver(q),
		ttl:   ttl,
		now:   time.Now,
		cache: make(map[string]cacheEntry),
	}
}

func (r *CachedPermissionResolver) LoadUserPermissions(ctx context.Context, tenantID, companyID, userID uuid.UUID) ([]string, map[string]bool, error) {
	key := tenantID.String() + "|" + companyID.String() + "|" + userID.String()
	now := r.now()
	r.mu.Lock()
	if entry, ok := r.cache[key]; ok && now.Before(entry.expiresAt) {
		roles := append([]string(nil), entry.roles...)
		perms := make(map[string]bool, len(entry.permissions))
		for k, v := range entry.permissions {
			perms[k] = v
		}
		r.mu.Unlock()
		return roles, perms, nil
	}
	r.mu.Unlock()

	roles, perms, err := r.inner.LoadUserPermissions(ctx, tenantID, companyID, userID)
	if err != nil {
		return nil, nil, err
	}

	r.mu.Lock()
	r.cache[key] = cacheEntry{
		roles:       append([]string(nil), roles...),
		permissions: cloneBoolMap(perms),
		expiresAt:   now.Add(r.ttl),
	}
	r.mu.Unlock()
	return roles, perms, nil
}

func cloneBoolMap(src map[string]bool) map[string]bool {
	out := make(map[string]bool, len(src))
	for k, v := range src {
		out[k] = v
	}
	return out
}

type txBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// BootstrapAdmin seeds the standard RBAC roles for the given tenant/company,
// upserts an auth_users record for the admin, and idempotently assigns the
// "System Administrator" role to userID. It returns true when a new role
// assignment row was inserted and false when it already existed.
func BootstrapAdmin(ctx context.Context, q Queryer, tenantID, companyID, userID uuid.UUID, username, passwordHash string) (bool, error) {
	if q == nil {
		return false, fmt.Errorf("database queryer is required")
	}
	if tenantID == uuid.Nil || companyID == uuid.Nil || userID == uuid.Nil {
		return false, fmt.Errorf("tenant_id, company_id, and user_id must be non-nil UUIDs")
	}
	username = strings.TrimSpace(username)
	if username == "" || strings.TrimSpace(passwordHash) == "" {
		return false, fmt.Errorf("username and password hash are required")
	}

	execQ := q
	var tx pgx.Tx
	if b, ok := q.(txBeginner); ok {
		var err error
		tx, err = b.Begin(ctx)
		if err != nil {
			return false, fmt.Errorf("begin bootstrap transaction: %w", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		execQ = tx
	}

	if _, err := execQ.Exec(ctx, `SELECT seed_standard_security_roles($1, $2)`, tenantID, companyID); err != nil {
		return false, fmt.Errorf("seed standard security roles: %w", err)
	}

	const upsertUser = `
INSERT INTO auth_users (id, tenant_id, company_id, username, password_hash, is_active)
VALUES ($1, $2, $3, $4, $5, true)
ON CONFLICT (id) DO UPDATE
SET tenant_id = EXCLUDED.tenant_id,
    company_id = EXCLUDED.company_id,
    username = EXCLUDED.username,
    password_hash = EXCLUDED.password_hash,
    is_active = true,
    updated_at = now()`
	if _, err := execQ.Exec(ctx, upsertUser, userID, tenantID, companyID, username, passwordHash); err != nil {
		return false, fmt.Errorf("upsert auth user: %w", err)
	}

	const assignQuery = `
INSERT INTO user_role_assignments (tenant_id, company_id, branch_id, user_id, role_id)
SELECT $1, $2, NULL, $3, r.id
FROM roles r
WHERE r.tenant_id = $1
  AND r.company_id = $2
  AND r.code = 'System Administrator'
  AND NOT EXISTS (
    SELECT 1
    FROM user_role_assignments ura
    WHERE ura.tenant_id = $1
      AND ura.company_id = $2
      AND ura.branch_id IS NULL
      AND ura.user_id = $3
      AND ura.role_id = r.id
  )`
	tag, err := execQ.Exec(ctx, assignQuery, tenantID, companyID, userID)
	if err != nil {
		return false, fmt.Errorf("assign system administrator role: %w", err)
	}
	if tx != nil {
		if err := tx.Commit(ctx); err != nil {
			return false, fmt.Errorf("commit bootstrap transaction: %w", err)
		}
	}
	return tag.RowsAffected() > 0, nil
}
