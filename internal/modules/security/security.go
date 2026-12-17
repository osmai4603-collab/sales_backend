package security

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	securityauth "github.com/osmai4603-collab/sales_backend/internal/modules/security/internal/auth"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security/internal/password"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security/internal/rbac"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security/internal/sod"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security/internal/webhook"
)

var (
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrInvalidScope      = errors.New("invalid tenant or company scope")
	ErrSegregationOfDuty = errors.New("segregation of duties violation")
)

type AuthContext = securityauth.Context
type Scope = securityauth.Scope

type Authorizer interface {
	Authorize(ctx context.Context, permission string) error
	CheckSegregationOfDuties(ctx context.Context, action string, creatorID uuid.UUID) error
	ExtractScope(ctx context.Context) (Scope, error)
}

// PermissionResolver resolves the effective permissions for a user from a
// durable store (e.g. PostgreSQL). Implementations must scope by tenant/company.
type PermissionResolver interface {
	LoadUserPermissions(ctx context.Context, tenantID, companyID, userID uuid.UUID) (roles []string, permissions map[string]bool, err error)
}

// StaticPermissionResolver resolves permissions from an in-memory role map.
// It is intended for unit tests and local tooling; production should use a
// DB-backed resolver.
type StaticPermissionResolver struct{}

func (StaticPermissionResolver) LoadUserPermissions(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ uuid.UUID) ([]string, map[string]bool, error) {
	// Static resolver has no user store; callers pass roles via AuthContext and
	// authorization falls back to rolePermissions when no DB roles are returned.
	return nil, nil, nil
}

type authorizer struct {
	resolver PermissionResolver
}

// NewAuthorizer creates an authorizer using the static role map.
func NewAuthorizer() Authorizer {
	return authorizer{}
}

// NewAuthorizerWithResolver creates an authorizer that resolves permissions via
// resolver. If resolver is nil, the static in-memory role map is used.
func NewAuthorizerWithResolver(resolver PermissionResolver) Authorizer {
	return authorizer{resolver: resolver}
}

func (a authorizer) Authorize(ctx context.Context, permission string) error {
	auth, ok := FromContext(ctx)
	if !ok {
		return ErrUnauthorized
	}

	permissions, err := a.resolvePermissions(ctx, auth)
	if err != nil {
		return err
	}

	// Union RBAC: effective permissions are the union of permissions granted by
	// all assigned roles. system.admin grants all permissions.
	// Read-only roles (e.g. Sales Auditor) should be modeled as read-only
	// permissions in the role/permission tables; union is intentional and
	// predictable.
	if permissions["system.admin"] || permissions["*"] || permissions[permission] {
		return nil
	}
	return ErrForbidden
}

func (a authorizer) resolvePermissions(ctx context.Context, auth AuthContext) (map[string]bool, error) {
	if a.resolver != nil {
		_, perms, err := a.resolver.LoadUserPermissions(ctx, auth.TenantID, auth.CompanyID, auth.UserID)
		if err != nil {
			return nil, fmt.Errorf("resolve permissions: %w", err)
		}
		// If the resolver returns a map (including empty), it is authoritative.
		// This ensures DB-backed RBAC reflects actual assignments.
		if perms != nil {
			return perms, nil
		}
	}
	// Fallback: static role map derived from roles carried in AuthContext.
	// Used by unit tests and when no DB resolver is configured.
	return rolePermissions(auth.Roles), nil
}

func (authorizer) CheckSegregationOfDuties(ctx context.Context, action string, creatorID uuid.UUID) error {
	auth, ok := FromContext(ctx)
	if !ok {
		return ErrUnauthorized
	}
	if sod.Conflicts(action, creatorID, auth.UserID) {
		return ErrSegregationOfDuty
	}
	return nil
}

func (authorizer) ExtractScope(ctx context.Context) (Scope, error) {
	auth, ok := FromContext(ctx)
	if !ok || auth.TenantID == uuid.Nil || auth.CompanyID == uuid.Nil {
		return Scope{}, ErrInvalidScope
	}
	return Scope{TenantID: auth.TenantID, CompanyID: auth.CompanyID, BranchID: auth.BranchID}, nil
}

func WithContext(ctx context.Context, auth AuthContext) context.Context {
	return securityauth.WithContext(ctx, auth)
}

func FromContext(ctx context.Context) (AuthContext, bool) {
	return securityauth.FromContext(ctx)
}

func rolePermissions(roles []string) map[string]bool {
	result := map[string]bool{}
	for _, role := range roles {
		switch role {
		case "Sales Representative":
			result["sales.read"] = true
			result["sales.create"] = true
		case "Sales Manager":
			result["sales.create"] = true
			result["sales.modify"] = true
			result["sales.approve"] = true
			result["sales.read"] = true
			result["pricing.read"] = true
			result["discount.approve"] = true
		case "Sales Accountant":
			result["sales.read"] = true
			result["pricing.read"] = true
		case "Cashier":
			result["sales.read"] = true
			result["sales.payment.record"] = true
		case "Sales Auditor":
			result["sales.read"] = true
			result["pricing.read"] = true
			result["customer.read"] = true
			result["audit.read"] = true
		case "Integration Operator":
			result["integration.retry"] = true
			result["integration.reconcile"] = true
		case "System Administrator":
			result["system.admin"] = true
		}
	}
	return result
}

func VerifyWebhookSignature(payload, signature []byte, secret []byte) bool {
	return webhook.VerifySignature(payload, signature, secret)
}

// IsReadPermission reports whether a permission is read-only. Exposed for
// policy decisions that need to distinguish read access.
func IsReadPermission(permission string) bool {
	return rbac.IsReadPermission(permission)
}

type AuthenticatedUser struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	CompanyID uuid.UUID `json:"company_id"`
	BranchID  uuid.UUID `json:"branch_id,omitempty"`
	Username  string    `json:"username"`
	Roles     []string  `json:"roles"`
}

type AuthService interface {
	Authenticate(ctx context.Context, username, plaintextPassword string) (AuthenticatedUser, error)
}

func HashPassword(plaintext string) (string, error) {
	return password.Hash(plaintext)
}

func VerifyPassword(plaintext, encodedHash string) bool {
	return password.Verify(plaintext, encodedHash)
}
