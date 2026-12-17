package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
)

type AuthService struct {
	q Queryer
}

func NewAuthService(q Queryer) *AuthService {
	return &AuthService{q: q}
}

func (s *AuthService) Authenticate(ctx context.Context, username, plaintextPassword string) (security.AuthenticatedUser, error) {
	username = strings.TrimSpace(username)
	if s == nil || s.q == nil || username == "" || plaintextPassword == "" {
		return security.AuthenticatedUser{}, security.ErrUnauthorized
	}

	const userQuery = `
SELECT id, tenant_id, company_id, branch_id, username, password_hash
FROM auth_users
WHERE username = $1
  AND is_active = true
LIMIT 1`

	rows, err := s.q.Query(ctx, userQuery, username)
	if err != nil {
		return security.AuthenticatedUser{}, fmt.Errorf("lookup auth user: %w", err)
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return security.AuthenticatedUser{}, fmt.Errorf("lookup auth user: %w", err)
		}
		return security.AuthenticatedUser{}, security.ErrUnauthorized
	}

	var (
		user       security.AuthenticatedUser
		branchID   *uuid.UUID
		storedHash string
	)
	if err := rows.Scan(&user.ID, &user.TenantID, &user.CompanyID, &branchID, &user.Username, &storedHash); err != nil {
		return security.AuthenticatedUser{}, fmt.Errorf("scan auth user: %w", err)
	}
	if err := rows.Err(); err != nil {
		return security.AuthenticatedUser{}, fmt.Errorf("lookup auth user: %w", err)
	}
	if branchID != nil {
		user.BranchID = *branchID
	}
	if !security.VerifyPassword(plaintextPassword, storedHash) {
		return security.AuthenticatedUser{}, security.ErrUnauthorized
	}

	roles, _, err := NewPermissionResolver(s.q).LoadUserPermissions(ctx, user.TenantID, user.CompanyID, user.ID)
	if err != nil {
		return security.AuthenticatedUser{}, fmt.Errorf("load auth user roles: %w", err)
	}
	user.Roles = roles
	return user, nil
}
