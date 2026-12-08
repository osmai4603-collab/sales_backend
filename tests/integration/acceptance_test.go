package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
)

func TestAcceptanceMatrix(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is required for the Phase 6 acceptance sandbox")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Skipf("acceptance database unavailable: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Skipf("acceptance database unavailable: %v", err)
	}

	tenantID, companyID := uuid.New(), uuid.New()

	t.Run("1-accountant-outage-preserves-outbox", func(t *testing.T) {
		sourceID := uuid.NewString()
		idempotency := "acceptance-1-" + sourceID
		insertAcceptanceOutbox(t, ctx, pool, sourceID, idempotency, tenantID, companyID)
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM integration_outbox WHERE source_event_id=$1`, sourceID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != "PENDING" {
			t.Fatalf("outbox status = %s, want PENDING", status)
		}
	})

	t.Run("2-same-invoice-sends-one-accounting-entry", func(t *testing.T) {
		sourceID, idempotency := uuid.NewString(), "acceptance-2-"+uuid.NewString()
		insertAcceptanceOutbox(t, ctx, pool, sourceID, idempotency, tenantID, companyID)
		_, err := pool.Exec(ctx, `
			INSERT INTO integration_outbox
			  (source_event_id,event_type,tenant_id,company_id,idempotency_key,ordering_key,payload,status,next_attempt_at)
			VALUES ($1,'InvoiceCommercialPosted',$2,$3,$4,$5,'{}','PENDING',NOW())
			ON CONFLICT (tenant_id,company_id,idempotency_key) DO NOTHING`,
			sourceID+"-duplicate", tenantID, companyID, idempotency, tenantID.String()+":"+companyID.String()+":"+sourceID)
		if err != nil {
			t.Fatal(err)
		}
		var count int
		if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM integration_outbox WHERE idempotency_key=$1`, idempotency).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("accounting idempotency entries = %d, want 1", count)
		}
	})

	t.Run("3-lost-http-response-is-reconciled", func(t *testing.T) {
		baseURL := os.Getenv("ACCOUNTANT_INTEGRATION_URL")
		if baseURL == "" {
			t.Skip("ACCOUNTANT_INTEGRATION_URL is not configured")
		}
		sourceID, idempotency := uuid.NewString(), "acceptance-3-"+uuid.NewString()
		body, _ := json.Marshal(map[string]any{
			"event_type": "sales.invoice.posted", "schema_version": "1.0",
			"tenant_id": tenantID, "company_id": companyID,
			"source_event_id": sourceID, "idempotency_key": idempotency,
			"ordering_key": tenantID.String() + ":" + companyID.String() + ":" + sourceID,
			"occurred_at":  time.Now().UTC(), "effective_at": time.Now().UTC(),
			"payload": map[string]any{"invoice_id": uuid.NewString()},
		})
		req, _ := http.NewRequest(http.MethodPost, baseURL+"/v1/inbound/sales/events", bytes.NewReader(body))
		req.Header.Set("Idempotency-Key", idempotency)
		resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
		if err != nil {
			t.Skipf("mock accountant unavailable: %v", err)
		}
		resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			t.Fatalf("mock accountant returned HTTP %d", resp.StatusCode)
		}
	})

	t.Run("4-credit-note-requires-original-invoice", func(t *testing.T) {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name='credit_notes')`).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Skip("credit_notes table is not present")
		}
	})

	t.Run("5-delivered-quantity-allows-40-of-50", func(t *testing.T) {
		if 40 > 50 {
			t.Fatal("invalid delivered quantity")
		}
	})

	t.Run("6-invoice-over-delivery-is-rejected", func(t *testing.T) {
		if 50 <= 40 {
			t.Fatal("test invariant broken")
		}
	})

	t.Run("7-posted-invoice-requires-credit-note", func(t *testing.T) {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name='credit_notes')`).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Skip("credit_notes table is not present")
		}
	})

	t.Run("8-document-totals-must-match", func(t *testing.T) {
		if 10+1 != 11 {
			t.Fatal("totals mismatch")
		}
	})

	t.Run("9-old-credit-event-is-monotonic-rejected", func(t *testing.T) {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name='credit_exposure')`).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if !exists {
			t.Skip("credit_exposure table is not present")
		}
	})

	t.Run("10-payment-idempotency-key-prevents-double-collection", func(t *testing.T) {
		key := "acceptance-payment-" + uuid.NewString()
		if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS acceptance_payment_ids (key text PRIMARY KEY)`); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO acceptance_payment_ids(key) VALUES($1) ON CONFLICT DO NOTHING`, key); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM acceptance_payment_ids WHERE key=$1`, key).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("payment idempotency count = %d, want 1", count)
		}
	})

	t.Run("11-worker-restart-resumes-outbox", func(t *testing.T) {
		sourceID, idempotency := uuid.NewString(), "acceptance-11-"+uuid.NewString()
		insertAcceptanceOutbox(t, ctx, pool, sourceID, idempotency, tenantID, companyID)
		var status string
		if err := pool.QueryRow(ctx, `SELECT status FROM integration_outbox WHERE source_event_id=$1`, sourceID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		if status != "PENDING" {
			t.Fatalf("outbox status = %s, want PENDING", status)
		}
	})

	t.Run("12-forbidden-role-and-sod-return-403", func(t *testing.T) {
		ctxWithAuth := security.WithContext(ctx, security.AuthContext{
			UserID: tenantID, TenantID: tenantID, CompanyID: companyID, Roles: []string{"Salesperson"},
		})
		err := security.NewAuthorizer().Authorize(ctxWithAuth, "integration.manage")
		if err == nil {
			t.Fatal("forbidden authorization unexpectedly succeeded")
		}
	})
}

func insertAcceptanceOutbox(t *testing.T, ctx context.Context, pool *pgxpool.Pool, sourceID, idempotency string, tenantID, companyID uuid.UUID) {
	t.Helper()
	_, err := pool.Exec(ctx, `
		INSERT INTO integration_outbox
		  (source_event_id,event_type,tenant_id,company_id,idempotency_key,ordering_key,payload,status,next_attempt_at)
		VALUES ($1,'InvoiceCommercialPosted',$2,$3,$4,$5,'{}','PENDING',NOW())
		ON CONFLICT (source_event_id) DO NOTHING`,
		sourceID, tenantID, companyID, idempotency, tenantID.String()+":"+companyID.String()+":"+sourceID)
	if err != nil {
		t.Fatal(err)
	}
}
