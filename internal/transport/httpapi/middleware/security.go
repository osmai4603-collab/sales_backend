package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
)

type JWTOptions struct {
	Issuer   string
	Audience string
}

func Authorization(authorizer security.Authorizer, permission string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if authorizer == nil {
			http.Error(w, "authorization unavailable", http.StatusInternalServerError)
			return
		}
		err := authorizer.Authorize(r.Context(), permission)
		switch {
		case errors.Is(err, security.ErrUnauthorized):
			http.Error(w, security.ErrUnauthorized.Error(), http.StatusUnauthorized)
		case errors.Is(err, security.ErrForbidden):
			http.Error(w, security.ErrForbidden.Error(), http.StatusForbidden)
		case err != nil:
			http.Error(w, "authorization failed", http.StatusInternalServerError)
		default:
			next.ServeHTTP(w, r)
		}
	})
}

func JWTClaims(next http.Handler, key []byte) http.Handler {
	return JWTClaimsWithOptions(next, key, JWTOptions{})
}

func JWTClaimsWithOptions(next http.Handler, key []byte, options JWTOptions) http.Handler {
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
			http.Error(w, security.ErrUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		token, err := jwt.Parse(tokenValue, func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return key, nil
		}, parserOptions...)
		if err != nil || !token.Valid {
			http.Error(w, security.ErrUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, security.ErrUnauthorized.Error(), http.StatusUnauthorized)
			return
		}
		auth, err := authContextFromClaims(claims)
		if err != nil {
			if errors.Is(err, security.ErrInvalidScope) {
				http.Error(w, err.Error(), http.StatusForbidden)
			} else {
				http.Error(w, security.ErrUnauthorized.Error(), http.StatusUnauthorized)
			}
			return
		}
		next.ServeHTTP(w, r.WithContext(security.WithContext(r.Context(), auth)))
	})
}

func bearerToken(header string) string {
	fields := strings.Fields(header)
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return ""
	}
	return fields[1]
}

func authContextFromClaims(claims jwt.MapClaims) (security.AuthContext, error) {
	userID, err := claimUUID(claims, "user_id")
	if err != nil || userID == uuid.Nil {
		return security.AuthContext{}, security.ErrUnauthorized
	}
	tenantID, err := claimUUID(claims, "tenant_id")
	if err != nil || tenantID == uuid.Nil {
		return security.AuthContext{}, security.ErrInvalidScope
	}
	companyID, err := claimUUID(claims, "company_id")
	if err != nil || companyID == uuid.Nil {
		return security.AuthContext{}, security.ErrInvalidScope
	}
	branchID, _ := claimUUID(claims, "branch_id")
	roles := claimStrings(claims, "roles")
	correlationID, _ := claims["correlation_id"].(string)
	return security.AuthContext{UserID: userID, TenantID: tenantID, CompanyID: companyID, BranchID: branchID, Roles: roles, CorrelationID: correlationID}, nil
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

func IssueJWT(user security.AuthenticatedUser, key []byte, options JWTOptions, ttl time.Duration) (string, int64, error) {
	if user.ID == uuid.Nil || user.TenantID == uuid.Nil || user.CompanyID == uuid.Nil {
		return "", 0, security.ErrInvalidScope
	}
	if len(key) == 0 {
		return "", 0, fmt.Errorf("jwt key is required")
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	now := time.Now().UTC()
	expiresAt := now.Add(ttl)
	claims := jwt.MapClaims{
		"user_id":    user.ID.String(),
		"tenant_id":  user.TenantID.String(),
		"company_id": user.CompanyID.String(),
		"roles":      user.Roles,
		"iat":        now.Unix(),
		"exp":        expiresAt.Unix(),
	}
	if user.BranchID != uuid.Nil {
		claims["branch_id"] = user.BranchID.String()
	}
	if iss := strings.TrimSpace(options.Issuer); iss != "" {
		claims["iss"] = iss
	}
	if aud := strings.TrimSpace(options.Audience); aud != "" {
		claims["aud"] = aud
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(key)
	if err != nil {
		return "", 0, fmt.Errorf("sign jwt: %w", err)
	}
	return signed, int64(ttl.Seconds()), nil
}
