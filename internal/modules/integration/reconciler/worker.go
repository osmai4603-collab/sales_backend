package reconciler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/internal/acl"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/internal/client"
)

type OutboxEvent struct {
	EventID       uuid.UUID
	SourceEventID string
	EventType     string
	TenantID      uuid.UUID
	CompanyID     uuid.UUID
	Idempotency   string
	AttemptCount  int
	Payload       []byte
	CreatedAt     time.Time
	PollEventID   string
}

type Config struct {
	BaseURL     string
	MaxAttempts int
}

type Metrics struct {
	PendingOutbox        int64
	DLQOutbox            int64
	OutboxLagSeconds     int64
	ReconciliationNeeded int64
}

const (
	publisherRequestTimeout = 15 * time.Second
	publishBatchTimeout     = 60 * time.Second
	publishLease            = 90 * time.Second
	publishBatchSize        = 3
)

func Reconcile(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE integration_outbox
		SET status='PUBLISH_RETRY_WAIT', next_attempt_at=NOW()
		WHERE status='RECONCILIATION_REQUIRED'`)
	if err != nil {
		return 0, err
	}
	_, _ = pool.Exec(ctx, `
		UPDATE accounting_references
		SET accounting_status='RETRY_WAIT', last_sync_at=NOW()
		WHERE accounting_status='RECONCILIATION_REQUIRED'`)
	return tag.RowsAffected(), nil
}

func ReplayDLQ(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	tag, err := pool.Exec(ctx, `
		UPDATE integration_outbox
		SET status='PUBLISH_RETRY_WAIT', attempt_count=0, next_attempt_at=NOW()
		WHERE status='DLQ'`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

func ReadMetrics(ctx context.Context, pool *pgxpool.Pool) (Metrics, error) {
	var metrics Metrics
	err := pool.QueryRow(ctx, `
		SELECT
		  COALESCE(COUNT(*) FILTER (WHERE status IN ('PENDING','PUBLISH_RETRY_WAIT','RECONCILIATION_REQUIRED')),0),
		  COALESCE(COUNT(*) FILTER (WHERE status='DLQ'),0),
		  COALESCE(EXTRACT(EPOCH FROM (NOW()-MIN(created_at) FILTER (WHERE status IN ('PENDING','PUBLISH_RETRY_WAIT'))))::bigint,0),
		  (SELECT COALESCE(COUNT(*),0) FROM accounting_references WHERE accounting_status='RECONCILIATION_REQUIRED')
		FROM integration_outbox`).Scan(
		&metrics.PendingOutbox, &metrics.DLQOutbox, &metrics.OutboxLagSeconds, &metrics.ReconciliationNeeded)
	return metrics, err
}

func Run(ctx context.Context, pool *pgxpool.Pool, config Config, wg *sync.WaitGroup) {
	if wg == nil {
		wg = &sync.WaitGroup{}
	}
	if config.MaxAttempts <= 0 {
		config.MaxAttempts = 8
	}
	httpClient := client.New(publisherRequestTimeout)
	wg.Add(2)
	go func() {
		defer wg.Done()
		publishLoop(ctx, pool, httpClient, config)
	}()
	go func() {
		defer wg.Done()
		statusLoop(ctx, pool, httpClient, config.BaseURL)
	}()
}

func MapOutboxEvent(event OutboxEvent) (acl.InboundWireEvent, error) {
	var payload any
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return acl.InboundWireEvent{}, fmt.Errorf("decode source payload: %w", err)
	}
	sourceEventID, err := uuid.Parse(event.SourceEventID)
	if err != nil {
		return acl.InboundWireEvent{}, fmt.Errorf("invalid source event id: %w", err)
	}
	aggregateID := uuid.Nil
	if rawPayload, ok := payload.(map[string]any); ok {
		for _, key := range aggregateKeys(event.EventType) {
			if raw, ok := rawPayload[key].(string); ok {
				if parsed, parseErr := uuid.Parse(raw); parseErr == nil {
					aggregateID = parsed
					break
				}
			}
		}
	}
	if aggregateID == uuid.Nil {
		return acl.InboundWireEvent{}, fmt.Errorf("source payload does not contain an aggregate id")
	}
	wire, err := acl.MapEvent(acl.SourceEvent{
		EventID: sourceEventID, EventType: event.EventType, TenantID: event.TenantID, CompanyID: event.CompanyID,
		AggregateID: aggregateID, OccurredAt: event.CreatedAt, EffectiveAt: event.CreatedAt, Payload: payload,
	})
	if err != nil {
		return acl.InboundWireEvent{}, err
	}
	wire.IdempotencyKey = event.Idempotency
	return wire, nil
}

func aggregateKeys(eventType string) []string {
	switch eventType {
	case "OrderConfirmed":
		return []string{"order_id"}
	case "DeliveryCompleted":
		return []string{"delivery_id"}
	case "InvoiceCommercialPosted":
		return []string{"invoice_id"}
	case "CreditNoteIssued":
		return []string{"credit_note_id"}
	case "DebitNoteIssued":
		return []string{"debit_note_id"}
	case "AdvanceReceived", "CustomerPaymentRecorded":
		return []string{"payment_id"}
	case "SalesRefundIssued", "RefundIssued":
		return []string{"refund_id"}
	default:
		return nil
	}
}

func publishLoop(ctx context.Context, pool *pgxpool.Pool, httpClient *http.Client, config Config) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		publishDue(ctx, pool, httpClient, config)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func publishDue(ctx context.Context, pool *pgxpool.Pool, httpClient *http.Client, config Config) {
	batchCtx, cancel := context.WithTimeout(ctx, publishBatchTimeout)
	defer cancel()
	rows, err := pool.Query(batchCtx, `
		WITH picked AS (
			SELECT event_id FROM integration_outbox
			WHERE (status IN ('PENDING','PUBLISH_RETRY_WAIT') OR (status='PROCESSING' AND next_attempt_at <= NOW()))
			  AND next_attempt_at <= NOW()
			ORDER BY created_at LIMIT $1 FOR UPDATE SKIP LOCKED
		)
		UPDATE integration_outbox AS outbox
		SET status='PROCESSING', next_attempt_at=NOW()+($2 * INTERVAL '1 second')
		FROM picked WHERE outbox.event_id=picked.event_id
		RETURNING outbox.event_id,outbox.source_event_id,outbox.event_type,outbox.tenant_id,
		          outbox.company_id,outbox.idempotency_key,outbox.attempt_count,outbox.payload,outbox.created_at`,
		publishBatchSize, int(publishLease/time.Second))
	if err != nil {
		log.Printf("claim outbox batch: %v", err)
		return
	}
	events := make([]OutboxEvent, 0, publishBatchSize)
	for rows.Next() {
		var event OutboxEvent
		if err := rows.Scan(&event.EventID, &event.SourceEventID, &event.EventType, &event.TenantID,
			&event.CompanyID, &event.Idempotency, &event.AttemptCount, &event.Payload, &event.CreatedAt); err != nil {
			log.Printf("scan outbox event: %v", err)
			rows.Close()
			return
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		log.Printf("read outbox batch: %v", err)
		rows.Close()
		return
	}
	rows.Close()
	if err := processClaimedEvents(batchCtx, events, func(eventCtx context.Context, event OutboxEvent) {
		publishOne(eventCtx, pool, httpClient, config, event)
	}); err != nil && err != context.Canceled {
		log.Printf("publish outbox batch: %v", err)
	}
}

func processClaimedEvents(ctx context.Context, events []OutboxEvent, publish func(context.Context, OutboxEvent)) error {
	for _, event := range events {
		if err := ctx.Err(); err != nil {
			return err
		}
		publish(ctx, event)
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return nil
}

func publishOne(ctx context.Context, pool *pgxpool.Pool, httpClient *http.Client, config Config, event OutboxEvent) {
	wire, err := MapOutboxEvent(event)
	if err != nil {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='ADMIN_ACTION_REQUIRED' WHERE event_id=$1`, event.EventID)
		recordAttempt(ctx, pool, event, 0, "MAPPING_ERROR", err.Error())
		return
	}
	body, err := json.Marshal(wire)
	if err != nil {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, config.BaseURL+"/v1/inbound/sales/events", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", event.Idempotency)
	req.Header.Set("X-Correlation-ID", event.EventID.String())
	req.Header.Set("X-Tenant-ID", event.TenantID.String())
	req.Header.Set("X-Company-ID", event.CompanyID.String())
	resp, err := httpClient.Do(req)
	if err != nil {
		recordAttempt(ctx, pool, event, 0, "NETWORK_ERROR", err.Error())
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='RECONCILIATION_REQUIRED' WHERE event_id=$1`, event.EventID)
		return
	}
	defer resp.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	recordAttempt(ctx, pool, event, resp.StatusCode, attemptCode(resp.StatusCode), string(responseBody))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='SUBMITTED',published_at=NOW() WHERE event_id=$1`, event.EventID)
		return
	}
	if resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		retry(ctx, pool, config.MaxAttempts, event, resp.StatusCode, "RETRYABLE_ERROR", string(responseBody))
		return
	}
	_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='ADMIN_ACTION_REQUIRED',attempt_count=attempt_count+1 WHERE event_id=$1`, event.EventID)
}

func recordAttempt(ctx context.Context, pool *pgxpool.Pool, event OutboxEvent, status int, code, message string) {
	_, _ = pool.Exec(ctx, `INSERT INTO integration_attempts(event_id,attempt_no,http_status,error_code,error_message)
		VALUES($1,$2,NULLIF($3,0),$4,$5)`, event.EventID, event.AttemptCount+1, status, code, message)
}

func retry(ctx context.Context, pool *pgxpool.Pool, maxAttempts int, event OutboxEvent, status int, code, message string) {
	attempt := event.AttemptCount + 1
	recordAttempt(ctx, pool, event, status, code, message)
	if attempt >= maxAttempts {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='DLQ',attempt_count=$2 WHERE event_id=$1`, event.EventID, attempt)
		return
	}
	delay := time.Duration(1<<min(attempt-1, 10))*time.Second + time.Duration(rand.Intn(1000))*time.Millisecond
	_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='PUBLISH_RETRY_WAIT',attempt_count=$2,next_attempt_at=NOW()+$3::interval
		WHERE event_id=$1`, event.EventID, attempt, fmt.Sprintf("%.3f seconds", delay.Seconds()))
}

func attemptCode(status int) string {
	if status == 0 {
		return "NETWORK_ERROR"
	}
	if status == http.StatusBadRequest || status == http.StatusUnprocessableEntity {
		return "SEMANTIC_REJECT"
	}
	return fmt.Sprintf("HTTP_%d", status)
}

func statusLoop(ctx context.Context, pool *pgxpool.Pool, httpClient *http.Client, baseURL string) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		pollStatuses(ctx, pool, httpClient, baseURL)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func pollStatuses(ctx context.Context, pool *pgxpool.Pool, httpClient *http.Client, baseURL string) {
	rows, err := pool.Query(ctx, `SELECT event_id,source_event_id,tenant_id,company_id,event_type,idempotency_key,attempt_count,payload
		FROM integration_outbox
		WHERE status IN ('SUBMITTED','RECEIVED','ACCEPTED','QUEUED','PROCESSING','PARTIALLY_POSTED','RETRY_WAIT','RECONCILIATION_REQUIRED')`)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var event OutboxEvent
		if rows.Scan(&event.EventID, &event.SourceEventID, &event.TenantID, &event.CompanyID,
			&event.EventType, &event.Idempotency, &event.AttemptCount, &event.Payload) != nil {
			return
		}
		event.PollEventID = event.SourceEventID
		pollOne(ctx, pool, httpClient, baseURL, event)
	}
}

func pollOne(ctx context.Context, pool *pgxpool.Pool, httpClient *http.Client, baseURL string, event OutboxEvent) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		baseURL+"/v1/inbound/sales/events/"+url.PathEscape(event.PollEventID), nil)
	if err != nil {
		return
	}
	req.Header.Set("X-Correlation-ID", event.EventID.String())
	req.Header.Set("X-Tenant-ID", event.TenantID.String())
	req.Header.Set("X-Company-ID", event.CompanyID.String())
	resp, err := httpClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='RECONCILIATION_REQUIRED',next_attempt_at=NOW() WHERE event_id=$1`, event.EventID)
		return
	}
	if resp.StatusCode != http.StatusOK {
		return
	}
	var envelope struct {
		Status           string `json:"status"`
		AccountingStatus string `json:"accounting_status"`
	}
	if json.NewDecoder(resp.Body).Decode(&envelope) != nil {
		return
	}
	status := envelope.AccountingStatus
	if status == "" {
		status = envelope.Status
	}
	switch status {
	case "POSTED", "NO_FINANCIAL_IMPACT":
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='COMPLETED',published_at=NOW() WHERE event_id=$1`, event.EventID)
	case "REJECTED", "ENGINE_REJECTED":
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='ADMIN_ACTION_REQUIRED' WHERE event_id=$1`, event.EventID)
	case "RECONCILIATION_REQUIRED", "TERMINAL_FAILED":
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='RECONCILIATION_REQUIRED' WHERE event_id=$1`, event.EventID)
	default:
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status=$2 WHERE event_id=$1`, event.EventID, status)
	}
}

func ClassifyPublisherStatus(status int) string {
	switch {
	case status >= 200 && status < 300:
		return "SUCCESS"
	case status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status >= 500:
		return "RETRY"
	default:
		return "ADMIN_ACTION_REQUIRED"
	}
}

func IsKnownAccountingStatus(status string) bool {
	switch status {
	case "RECEIVED", "ACCEPTED", "QUEUED", "PROCESSING", "SUBMITTED", "PARTIALLY_POSTED",
		"RETRY_WAIT", "POSTED", "NO_FINANCIAL_IMPACT", "REJECTED", "ENGINE_REJECTED",
		"RECONCILIATION_REQUIRED", "TERMINAL_FAILED":
		return true
	default:
		return false
	}
}
