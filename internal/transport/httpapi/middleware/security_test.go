package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
)

func TestIssueJWTRoundTrip(t *testing.T) {
	key := []byte("test-secret")
	user := security.AuthenticatedUser{
		ID:        uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
		TenantID:  uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
		CompanyID: uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc"),
		Username:  "admin",
		Roles:     []string{"System Administrator"},
	}
	token, expiresIn, err := IssueJWT(user, key, JWTOptions{Issuer: "sales-backend", Audience: "sales-frontend"}, 2*time.Hour)
	if err != nil {
		t.Fatalf("issue jwt: %v", err)
	}
	if token == "" || expiresIn != 7200 {
		t.Fatalf("unexpected token result: token=%q expiresIn=%d", token, expiresIn)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth, ok := security.FromContext(r.Context())
		if !ok {
			t.Fatal("expected auth context")
		}
		if auth.UserID != user.ID || auth.TenantID != user.TenantID || auth.CompanyID != user.CompanyID {
			t.Fatalf("unexpected auth context: %+v", auth)
		}
		if len(auth.Roles) != 1 || auth.Roles[0] != "System Administrator" {
			t.Fatalf("unexpected roles: %#v", auth.Roles)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	JWTClaimsWithOptions(next, key, JWTOptions{Issuer: "sales-backend", Audience: "sales-frontend"}).ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestIssueJWTRequiresScope(t *testing.T) {
	_, _, err := IssueJWT(security.AuthenticatedUser{}, []byte("k"), JWTOptions{}, time.Hour)
	if err == nil {
		t.Fatal("expected error for missing scope")
	}
}

func TestJWTClaimsRejectsInvalidToken(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer not-a-token")
	rec := httptest.NewRecorder()
	JWTClaims(next, []byte("secret")).ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
	_ = jwt.SigningMethodHS256
}
