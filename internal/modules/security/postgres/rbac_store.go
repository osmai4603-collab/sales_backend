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
