package security

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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

type AuthContext struct {
	UserID        uuid.UUID
	TenantID      uuid.UUID
	CompanyID     uuid.UUID
	BranchID      uuid.UUID
	Roles         []string
	CorrelationID string
}

type Scope struct {
	TenantID  uuid.UUID
	CompanyID uuid.UUID
	BranchID  uuid.UUID
}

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

var (
	defaultAuthorizerMu sync.RWMutex
	defaultResolver     PermissionResolver
)

func NewAuthorizer() Authorizer {
	defaultAuthorizerMu.RLock()
	r := defaultResolver
	defaultAuthorizerMu.RUnlock()
	return authorizer{resolver: r}
}

// NewAuthorizerWithResolver creates an authorizer that resolves permissions via
// resolver. If resolver is nil, the static in-memory role map is used.
func NewAuthorizerWithResolver(resolver PermissionResolver) Authorizer {
	return authorizer{resolver: resolver}
}

// SetDefaultAuthorizerResolver configures the package-level resolver used by
// NewAuthorizer() and AuthorizationMiddleware(). Pass nil to restore static
// role-map behavior.
func SetDefaultAuthorizerResolver(resolver PermissionResolver) {
	defaultAuthorizerMu.Lock()
	defaultResolver = resolver
	defaultAuthorizerMu.Unlock()
}

func AuthorizationMiddleware(permission string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := NewAuthorizer().Authorize(r.Context(), permission)
		switch {
		case errors.Is(err, ErrUnauthorized):
			http.Error(w, ErrUnauthorized.Error(), http.StatusUnauthorized)
		case errors.Is(err, ErrForbidden):
			http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
		case err != nil:
			http.Error(w, "authorization failed", http.StatusInternalServerError)
		default:
			next.ServeHTTP(w, r)
		}
	})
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

type contextKey struct{}

func WithContext(ctx context.Context, auth AuthContext) context.Context {
	return context.WithValue(ctx, contextKey{}, auth)
}

func FromContext(ctx context.Context) (AuthContext, bool) {
	auth, ok := ctx.Value(contextKey{}).(AuthContext)
	return auth, ok
}

// JWTMiddlewareOptions configures JWT validation. Issuer/Audience are optional
// but validated when configured.
type JWTMiddlewareOptions struct {
	Issuer   string
	Audience string
}

func JWTClaimsMiddleware(next http.Handler, key []byte) http.Handler {
	return JWTClaimsMiddlewareWithOptions(next, key, JWTMiddlewareOptions{})
}

func JWTClaimsMiddlewareWithOptions(next http.Handler, key []byte, options JWTMiddlewareOptions) http.Handler {
	parserOptions := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	}
	if strings.TrimSpace(options.Issuer) != "" {
		parserOptions = append(parserOptions, jwt.WithIssuer(strings.TrimSpace(options.Issuer)))
	}
	if strings.TrimSpace(options.Audience) != "" {
		parserOptions = append(parserOptions, jwt.WithAudience(strings.TrimSpace(options.Audience)))
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenValue := bearerToken(r.Header.Get("Authorization"))
		if tokenValue == "" {
			http.Error(w, ErrUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		token, err := jwt.Parse(tokenValue, func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return key, nil
		}, parserOptions...)
		if err != nil || !token.Valid {
			http.Error(w, ErrUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, ErrUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		auth, err := authContextFromClaims(claims)
		if err != nil {
			if errors.Is(err, ErrInvalidScope) {
				http.Error(w, err.Error(), http.StatusForbidden)
			} else {
				http.Error(w, ErrUnauthorized.Error(), http.StatusUnauthorized)
			}
			return
		}
		next.ServeHTTP(w, r.WithContext(WithContext(r.Context(), auth)))
	})
}

func bearerToken(header string) string {
	fields := strings.Fields(header)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ""
	}
	return fields[1]
}

func authContextFromClaims(claims jwt.MapClaims) (AuthContext, error) {
	userID, err := claimUUID(claims, "user_id")
	if err != nil || userID == uuid.Nil {
		return AuthContext{}, ErrUnauthorized
	}
	tenantID, err := claimUUID(claims, "tenant_id")
	if err != nil || tenantID == uuid.Nil {
		return AuthContext{}, ErrInvalidScope
	}
	companyID, err := claimUUID(claims, "company_id")
	if err != nil || companyID == uuid.Nil {
		return AuthContext{}, ErrInvalidScope
	}
	branchID, _ := claimUUID(claims, "branch_id")
	roles := claimStrings(claims, "roles")
	correlationID, _ := claims["correlation_id"].(string)
	return AuthContext{UserID: userID, TenantID: tenantID, CompanyID: companyID, BranchID: branchID, Roles: roles, CorrelationID: correlationID}, nil
}

func claimUUID(claims jwt.MapClaims, name string) (uuid.UUID, error) {
	value, ok := claims[name].(string)
	if !ok {
		return uuid.Nil, fmt.Errorf("missing %s", name)
	}
	return uuid.Parse(value)
}

func claimStrings(claims jwt.MapClaims, name string) []string {
	values, ok := claims[name].([]any)
	if !ok {
		if raw, ok := claims[name].([]string); ok {
			return raw
		}
		return nil
	}
	result := make([]string, 0, len(values))
	for _, value := range values {
		if text, ok := value.(string); ok {
			result = append(result, text)
		}
	}
	return result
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
