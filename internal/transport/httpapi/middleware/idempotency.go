package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

var (
	ErrIdempotencyKeyRequired = errors.New("idempotency key required")
	ErrIdempotencyKeyReused   = errors.New("idempotency key reused")
	ErrIdempotencyInProgress  = errors.New("idempotency request in progress")
)

type IdempotencyResult struct {
	Owner      bool
	StatusCode int
	Body       []byte
}

type IdempotencyStore interface {
	Begin(ctx context.Context, tenantID, companyID uuid.UUID, method, routePattern, key, requestHash string) (IdempotencyResult, error)
	Complete(ctx context.Context, tenantID, companyID uuid.UUID, method, routePattern, key string, statusCode int, body []byte) error
}

type postgresIdempotencyStore struct {
	uow db.UnitOfWork
}

func NewPostgresIdempotencyStore(uow db.UnitOfWork) IdempotencyStore {
	return &postgresIdempotencyStore{uow: uow}
}

func (s *postgresIdempotencyStore) Begin(ctx context.Context, tenantID, companyID uuid.UUID, method, routePattern, key, requestHash string) (IdempotencyResult, error) {
	var result IdempotencyResult
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		tag, err := tx.Exec(ctx, `
			INSERT INTO http_idempotency_keys
				(tenant_id,company_id,method,route_pattern,idempotency_key,request_hash)
			VALUES ($1,$2,$3,$4,$5,$6)
			ON CONFLICT (tenant_id,company_id,method,route_pattern,idempotency_key) DO NOTHING`,
			tenantID, companyID, method, routePattern, key, requestHash)
		if err != nil {
			return err
		}
		inserted := tag.RowsAffected() > 0
		rows, err := tx.Query(ctx, `
			SELECT request_hash,status_code,response_body
			FROM http_idempotency_keys
			WHERE tenant_id=$1 AND company_id=$2 AND method=$3 AND route_pattern=$4 AND idempotency_key=$5
			FOR UPDATE`, tenantID, companyID, method, routePattern, key)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return errors.New("idempotency record missing")
		}
		var storedHash string
		var statusCode *int
		var body []byte
		if err := rows.Scan(&storedHash, &statusCode, &body); err != nil {
			return err
		}
		if storedHash != requestHash {
			return ErrIdempotencyKeyReused
		}
		if statusCode != nil {
			result.StatusCode = *statusCode
			result.Body = body
			return nil
		}
		if inserted {
			result.Owner = true
			return nil
		}
		return ErrIdempotencyInProgress
	})
	return result, err
}

func (s *postgresIdempotencyStore) Complete(ctx context.Context, tenantID, companyID uuid.UUID, method, routePattern, key string, statusCode int, body []byte) error {
	return s.uow.WithinTx(ctx, func(tx db.Tx) error {
		_, err := tx.Exec(ctx, `
			UPDATE http_idempotency_keys
			SET status_code=$6,response_body=$7,expires_at=now()+interval '24 hours'
			WHERE tenant_id=$1 AND company_id=$2 AND method=$3 AND route_pattern=$4 AND idempotency_key=$5`,
			tenantID, companyID, method, routePattern, key, statusCode, body)
		return err
	})
}

func Idempotency(store IdempotencyStore, routePattern string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			writeIdempotencyError(w, r, http.StatusBadRequest, "bad_request", "Idempotency-Key is required")
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			writeIdempotencyError(w, r, http.StatusBadRequest, "bad_request", "invalid request body")
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		hash := sha256.Sum256(body)
		requestHash := hex.EncodeToString(hash[:])

		auth, ok := security.FromContext(r.Context())
		if !ok {
			writeIdempotencyError(w, r, http.StatusUnauthorized, "unauthorized", "authentication required")
			return
		}
		if store == nil {
			next.ServeHTTP(w, r)
			return
		}

		var result IdempotencyResult
		var beginErr error
		for attempt := 0; attempt < 100; attempt++ {
			result, beginErr = store.Begin(r.Context(), auth.TenantID, auth.CompanyID, r.Method, routePattern, key, requestHash)
			if errors.Is(beginErr, ErrIdempotencyInProgress) {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			break
		}
		if errors.Is(beginErr, ErrIdempotencyKeyReused) {
			writeIdempotencyError(w, r, http.StatusConflict, "idempotency_key_reused", "Idempotency-Key was reused with a different request payload")
			return
		}
		if beginErr != nil {
			writeIdempotencyError(w, r, http.StatusInternalServerError, "internal_error", "idempotency storage unavailable")
			return
		}
		if result.StatusCode != 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(result.StatusCode)
			_, _ = w.Write(result.Body)
			return
		}

		recorder := newIdempotencyResponseRecorder(w)
		next.ServeHTTP(recorder, r)
		if result.Owner {
			if err := store.Complete(r.Context(), auth.TenantID, auth.CompanyID, r.Method, routePattern, key, recorder.statusCode, recorder.body.Bytes()); err != nil {
				return
			}
		}
	})
}

func writeIdempotencyError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, `{"error":{"code":"`+code+`","message":"`+message+`"}}`)
}

type idempotencyResponseRecorder struct {
	w          http.ResponseWriter
	header     http.Header
	body       bytes.Buffer
	statusCode int
}

func newIdempotencyResponseRecorder(w http.ResponseWriter) *idempotencyResponseRecorder {
	return &idempotencyResponseRecorder{w: w, header: make(http.Header), statusCode: http.StatusOK}
}

func (r *idempotencyResponseRecorder) Header() http.Header { return r.header }
func (r *idempotencyResponseRecorder) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	for key, values := range r.header {
		for _, value := range values {
			r.w.Header().Add(key, value)
		}
	}
	r.w.WriteHeader(statusCode)
}
func (r *idempotencyResponseRecorder) Write(body []byte) (int, error) {
	if r.statusCode == 0 {
		r.statusCode = http.StatusOK
	}
	_, _ = r.body.Write(body)
	return r.w.Write(body)
}
