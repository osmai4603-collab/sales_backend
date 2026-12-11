package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
)

type memoryIdempotencyStore struct {
	mu      sync.Mutex
	records map[string]IdempotencyResult
	hashes  map[string]string
}

func (s *memoryIdempotencyStore) Begin(_ context.Context, tenantID, companyID uuid.UUID, method, routePattern, key, requestHash string) (IdempotencyResult, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := tenantID.String() + companyID.String() + method + routePattern + key
	if hash, ok := s.hashes[id]; ok && hash != requestHash {
		return IdempotencyResult{}, ErrIdempotencyKeyReused
	}
	if result, ok := s.records[id]; ok {
		return result, nil
	}
	s.hashes[id] = requestHash
	s.records[id] = IdempotencyResult{Owner: true}
	return IdempotencyResult{Owner: true}, nil
}

func (s *memoryIdempotencyStore) Complete(_ context.Context, tenantID, companyID uuid.UUID, method, routePattern, key string, statusCode int, body []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	id := tenantID.String() + companyID.String() + method + routePattern + key
	s.records[id] = IdempotencyResult{StatusCode: statusCode, Body: append([]byte(nil), body...)}
	return nil
}

func idempotencyTestRequest(method, route, key, body string) *http.Request {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, route, nil)
	} else {
		req = httptest.NewRequest(method, route, strings.NewReader(body))
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	auth := security.AuthContext{TenantID: uuid.New(), CompanyID: uuid.New(), UserID: uuid.New()}
	return req.WithContext(security.WithContext(req.Context(), auth))
}

func TestIdempotencyRequiresKey(t *testing.T) {
	req := idempotencyTestRequest(http.MethodPost, "/api/v1/orders", "", "")
	rec := httptest.NewRecorder()
	Idempotency(nil, "POST /api/v1/orders", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

func TestIdempotencyReplayAndConflict(t *testing.T) {
	store := &memoryIdempotencyStore{records: make(map[string]IdempotencyResult), hashes: make(map[string]string)}
	calls := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"created"}`))
	})
	handler := Idempotency(store, "POST /api/v1/orders", next)

	tenantID, companyID := uuid.New(), uuid.New()
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", strings.NewReader(`{"name":"x"}`))
		req = req.WithContext(security.WithContext(req.Context(), security.AuthContext{TenantID: tenantID, CompanyID: companyID, UserID: uuid.New()}))
		req.Header.Set("Idempotency-Key", "same-key")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if i == 0 && rec.Code != http.StatusCreated {
			t.Fatalf("got %d", rec.Code)
		}
	}
	if calls != 1 {
		t.Fatalf("service called %d times, want 1", calls)
	}

	conflictReq := httptest.NewRequest(http.MethodPost, "/api/v1/orders", strings.NewReader(`{"name":"y"}`))
	conflictReq = conflictReq.WithContext(security.WithContext(conflictReq.Context(), security.AuthContext{TenantID: tenantID, CompanyID: companyID, UserID: uuid.New()}))
	conflictReq.Header.Set("Idempotency-Key", "same-key")
	conflictRec := httptest.NewRecorder()
	handler.ServeHTTP(conflictRec, conflictReq)
	if conflictRec.Code != http.StatusConflict {
		t.Fatalf("got %d, want 409", conflictRec.Code)
	}
}
