package security

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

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

type authorizer struct{}

func NewAuthorizer() Authorizer { return authorizer{} }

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

func (authorizer) Authorize(ctx context.Context, permission string) error {
	auth, ok := FromContext(ctx)
	if !ok {
		return ErrUnauthorized
	}
	if hasRole(auth.Roles, "Sales Auditor") {
		if rbac.IsReadPermission(permission) {
			return nil
		}
		return ErrForbidden
	}
	if hasRole(auth.Roles, "Integration Operator") {
		if strings.HasPrefix(permission, "integration.") {
			return nil
		}
		return ErrForbidden
	}
	if hasRole(auth.Roles, "System Administrator") {
		return nil
	}
	permissions := rolePermissions(auth.Roles)
	if permissions["*"] || permissions[permission] {
		return nil
	}
	return ErrForbidden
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

func JWTClaimsMiddleware(next http.Handler, key []byte) http.Handler {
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
		}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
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
	if err != nil {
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

func hasRole(roles []string, wanted string) bool {
	for _, role := range roles {
		if role == wanted {
			return true
		}
	}
	return false
}

func rolePermissions(roles []string) map[string]bool {
	result := map[string]bool{}
	for _, role := range roles {
		switch role {
		case "Sales Representative":
			result["sales.create"] = true
			result["sales.read"] = true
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
		}
	}
	return result
}

func VerifyWebhookSignature(payload, signature []byte, secret []byte) bool {
	return webhook.VerifySignature(payload, signature, secret)
}
