package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security/internal/webhook"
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
	handler := JWTClaimsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), secret)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing token: got status %d", rec.Code)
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
