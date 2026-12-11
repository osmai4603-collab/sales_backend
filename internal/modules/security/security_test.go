package security_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	. "github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security/internal/webhook"
	httpmiddleware "github.com/osmai4603-collab/sales_backend/internal/transport/httpapi/middleware"
)

func TestAuditorCanReadButCannotWrite(t *testing.T) {
	ctx := WithContext(t.Context(), AuthContext{
		UserID: uuid.New(), TenantID: uuid.New(), CompanyID: uuid.New(),
		Roles: []string{"Sales Auditor"},
	})
	authorizer := NewAuthorizer()
	if err := authorizer.Authorize(ctx, "sales.read"); err != nil {
		t.Fatalf("auditor read denied: %v", err)
	}
	if err := authorizer.Authorize(ctx, "sales.create"); err != ErrForbidden {
		t.Fatalf("auditor write should be forbidden, got %v", err)
	}
}

func TestIntegrationOperatorIsLimited(t *testing.T) {
	ctx := WithContext(t.Context(), AuthContext{
		UserID: uuid.New(), TenantID: uuid.New(), CompanyID: uuid.New(),
		Roles: []string{"Integration Operator"},
	})
	authorizer := NewAuthorizer()
	if err := authorizer.Authorize(ctx, "integration.retry"); err != nil {
		t.Fatalf("integration retry denied: %v", err)
	}
	if err := authorizer.Authorize(ctx, "sales.create"); err != ErrForbidden {
		t.Fatalf("integration operator sales access should be forbidden, got %v", err)
	}
}

func TestAuthorizationMiddlewareEnforcesRolePermissions(t *testing.T) {
	tests := []struct {
		name       string
		role       string
		permission string
		wantStatus int
	}{
		{name: "auditor cannot create", role: "Sales Auditor", permission: "sales.create", wantStatus: http.StatusForbidden},
		{name: "cashier cannot approve", role: "Cashier", permission: "sales.approve", wantStatus: http.StatusForbidden},
		{name: "cashier can record payment", role: "Cashier", permission: "sales.payment.record", wantStatus: http.StatusNoContent},
		{name: "integration operator cannot create", role: "Integration Operator", permission: "sales.create", wantStatus: http.StatusForbidden},
		{name: "manager can approve", role: "Sales Manager", permission: "sales.approve", wantStatus: http.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := httpmiddleware.Authorization(NewAuthorizer(), tt.permission, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			req = req.WithContext(WithContext(req.Context(), AuthContext{
				UserID: uuid.New(), TenantID: uuid.New(), CompanyID: uuid.New(),
				Roles: []string{tt.role},
			}))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Fatalf("got status %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

func TestMultiRoleUnionAndAdminPrecedence(t *testing.T) {
	// Sales Auditor (read-only) + Sales Manager (write) => union grants write.
	ctx := WithContext(t.Context(), AuthContext{
		UserID: uuid.New(), TenantID: uuid.New(), CompanyID: uuid.New(),
		Roles: []string{"Sales Auditor", "Sales Manager"},
	})
	authz := NewAuthorizer()
	if err := authz.Authorize(ctx, "sales.create"); err != nil {
		t.Fatalf("multi-role user should get union permissions, got %v", err)
	}
	if err := authz.Authorize(ctx, "sales.read"); err != nil {
		t.Fatalf("multi-role user should retain read permission, got %v", err)
	}

	// System Administrator grants all (including non-read) regardless of other roles.
	adminCtx := WithContext(t.Context(), AuthContext{
		UserID: uuid.New(), TenantID: uuid.New(), CompanyID: uuid.New(),
		Roles: []string{"Cashier", "System Administrator"},
	})
	if err := authz.Authorize(adminCtx, "sales.approve"); err != nil {
		t.Fatalf("system administrator should be allowed, got %v", err)
	}
	if err := authz.Authorize(adminCtx, "integration.retry"); err != nil {
		t.Fatalf("system administrator should be allowed for integration permission, got %v", err)
	}
}

func TestSegregationOfDuties(t *testing.T) {
	userID := uuid.New()
	ctx := WithContext(t.Context(), AuthContext{UserID: userID, TenantID: uuid.New(), CompanyID: uuid.New()})
	authorizer := NewAuthorizer()
	if err := authorizer.CheckSegregationOfDuties(ctx, "approve_invoice", userID); err != ErrSegregationOfDuty {
		t.Fatalf("same creator/approver should be rejected, got %v", err)
	}
	if err := authorizer.CheckSegregationOfDuties(ctx, "approve_invoice", uuid.New()); err != nil {
		t.Fatalf("different creator/approver should be allowed: %v", err)
	}
}

func TestJWTMiddlewareRejectsMissingScope(t *testing.T) {
	secret := []byte("test-secret")
	handler := httpmiddleware.JWTClaims(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), secret)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: got status %d", rec.Code)
	}
}

func signedToken(t *testing.T, secret []byte, claims jwt.MapClaims) string {
	t.Helper()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestJWTMiddlewareRejectsMissingOrExpiredExp(t *testing.T) {
	secret := []byte("test-secret")
	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()

	tests := []struct {
		name   string
		claims jwt.MapClaims
	}{
		{
			name: "missing exp",
			claims: jwt.MapClaims{
				"user_id": userID.String(), "tenant_id": tenantID.String(), "company_id": companyID.String(),
				"roles": []string{"Sales Manager"}, "iat": time.Now().Unix(),
			},
		},
		{
			name: "expired",
			claims: jwt.MapClaims{
				"user_id": userID.String(), "tenant_id": tenantID.String(), "company_id": companyID.String(),
				"roles": []string{"Sales Manager"},
				"iat":   time.Now().Add(-2 * time.Hour).Unix(),
				"exp":   time.Now().Add(-1 * time.Hour).Unix(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := httpmiddleware.JWTClaims(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}), secret)
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", "Bearer "+signedToken(t, secret, tt.claims))
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("got status %d, want %d", rec.Code, http.StatusUnauthorized)
			}
		})
	}
}

func TestJWTMiddlewareAcceptsValidTokenAndEnforcesIssuerAudience(t *testing.T) {
	secret := []byte("test-secret")
	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()
	baseClaims := jwt.MapClaims{
		"user_id": userID.String(), "tenant_id": tenantID.String(), "company_id": companyID.String(),
		"roles": []string{"Sales Manager"},
		"iat":   time.Now().Add(-time.Minute).Unix(),
		"exp":   time.Now().Add(time.Hour).Unix(),
		"iss":   "sales-backend",
		"aud":   []string{"sales-api"},
	}

	// Valid token with issuer/audience configured.
	var gotAuth AuthContext
	handler := httpmiddleware.JWTClaimsWithOptions(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ok bool
		gotAuth, ok = FromContext(r.Context())
		if !ok {
			t.Fatal("expected auth context")
		}
		w.WriteHeader(http.StatusNoContent)
	}), secret, httpmiddleware.JWTOptions{Issuer: "sales-backend", Audience: "sales-api"})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+signedToken(t, secret, baseClaims))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusNoContent)
	}
	if gotAuth.UserID != userID || gotAuth.TenantID != tenantID || gotAuth.CompanyID != companyID {
		t.Fatalf("unexpected auth context: %+v", gotAuth)
	}

	// Wrong audience rejected.
	badAud := jwt.MapClaims{}
	for k, v := range baseClaims {
		badAud[k] = v
	}
	badAud["aud"] = []string{"other"}
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("Authorization", "Bearer "+signedToken(t, secret, badAud))
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("wrong audience: got status %d, want %d", rec2.Code, http.StatusUnauthorized)
	}
}

func TestWebhookSignature(t *testing.T) {
	payload := []byte(`{"event":"invoice.approved"}`)
	macSecret := []byte("integration-secret")
	mac := hmac.New(sha256.New, macSecret)
	_, _ = mac.Write(payload)
	signature := []byte("sha256=" + hex.EncodeToString(mac.Sum(nil)))
	if !VerifyWebhookSignature(payload, signature, macSecret) {
		t.Fatal("valid webhook signature rejected")
	}
	invalid := []byte("not-a-signature")
	if VerifyWebhookSignature(payload, invalid, macSecret) {
		t.Fatal("invalid webhook signature accepted")
	}
}

func TestTimestampedWebhookReplayProtection(t *testing.T) {
	payload := []byte(`{"event":"invoice.approved"}`)
	secret := []byte("integration-secret")
	now := time.Unix(1700000000, 0)
	timestamp := "1700000000"
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(payload)
	signature := []byte("sha256=" + hex.EncodeToString(mac.Sum(nil)))
	replay := webhook.NewReplayGuard(5 * time.Minute)

	if err := webhook.VerifyTimestampedRequest(payload, signature, timestamp, "nonce-1", secret, now, 5*time.Minute, replay); err != nil {
		t.Fatalf("valid timestamped webhook rejected: %v", err)
	}
	if err := webhook.VerifyTimestampedRequest(payload, signature, timestamp, "nonce-1", secret, now, 5*time.Minute, replay); err != webhook.ErrReplay {
		t.Fatalf("replayed webhook should be rejected, got %v", err)
	}
	if err := webhook.VerifyTimestampedRequest(payload, signature, "1699990000", "nonce-2", secret, now, 5*time.Minute, replay); err != webhook.ErrInvalidTimestamp {
		t.Fatalf("stale webhook should be rejected, got %v", err)
	}
}

// fakePermissionResolver is a test double for DB-backed RBAC.
type fakePermissionResolver struct {
	roles []string
	perms map[string]bool
	err   error
}

func (f fakePermissionResolver) LoadUserPermissions(_ context.Context, _, _, _ uuid.UUID) ([]string, map[string]bool, error) {
	if f.err != nil {
		return nil, nil, f.err
	}
	// Return a copy to mimic real resolver behavior.
	out := make(map[string]bool, len(f.perms))
	for k, v := range f.perms {
		out[k] = v
	}
	return append([]string(nil), f.roles...), out, nil
}

func TestDBBackedRBACUsesResolverPermissions(t *testing.T) {
	tenantID, companyID, userID := uuid.New(), uuid.New(), uuid.New()
	authz := NewAuthorizerWithResolver(fakePermissionResolver{
		roles: []string{"Custom Role"},
		perms: map[string]bool{"sales.read": true, "pricing.read": true},
	})
	ctx := WithContext(t.Context(), AuthContext{UserID: userID, TenantID: tenantID, CompanyID: companyID, Roles: []string{"ignored"}})
	if err := authz.Authorize(ctx, "sales.read"); err != nil {
		t.Fatalf("expected DB-backed read permission, got %v", err)
	}
	if err := authz.Authorize(ctx, "sales.create"); err != ErrForbidden {
		t.Fatalf("expected DB-backed deny, got %v", err)
	}
}

func TestDBBackedRBACSystemAdminFromResolver(t *testing.T) {
	authz := NewAuthorizerWithResolver(fakePermissionResolver{
		roles: []string{"System Administrator"},
		perms: map[string]bool{"system.admin": true},
	})
	ctx := WithContext(t.Context(), AuthContext{UserID: uuid.New(), TenantID: uuid.New(), CompanyID: uuid.New()})
	if err := authz.Authorize(ctx, "sales.create"); err != nil {
		t.Fatalf("system.admin from resolver should allow, got %v", err)
	}
}

func TestDBBackedRBACEmptyPermissionsDenied(t *testing.T) {
	// Resolver returns an empty (non-nil) map: authoritative "no permissions".
	authz := NewAuthorizerWithResolver(fakePermissionResolver{
		roles: []string{},
		perms: map[string]bool{},
	})
	ctx := WithContext(t.Context(), AuthContext{UserID: uuid.New(), TenantID: uuid.New(), CompanyID: uuid.New(), Roles: []string{"Sales Manager"}})
	if err := authz.Authorize(ctx, "sales.read"); err != ErrForbidden {
		t.Fatalf("expected deny when resolver returns empty permissions, got %v", err)
	}
}
