package main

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
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration"
	"github.com/shopspring/decimal"
)

type outboxEvent struct {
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

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	databaseURL := os.Getenv("DATABASE_URL")
	integrationURL := os.Getenv("ACCOUNTANT_INTEGRATION_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if integrationURL == "" {
		log.Fatal("ACCOUNTANT_INTEGRATION_URL is required")
	}
	maxAttempts := 8
	if raw := os.Getenv("INTEGRATION_MAX_ATTEMPTS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			maxAttempts = parsed
		}
	}

	log.Println("worker started")
	go publisherLoop(ctx, pool, integrationURL, maxAttempts)
	go statusPollerLoop(ctx, pool, integrationURL)
	go creditSyncLoop(ctx, pool)
	<-ctx.Done()
	log.Println("worker stopped")
}

func publisherLoop(ctx context.Context, pool *pgxpool.Pool, baseURL string, maxAttempts int) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		publishDue(ctx, pool, baseURL, maxAttempts)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func publishDue(ctx context.Context, pool *pgxpool.Pool, baseURL string, maxAttempts int) {
	rows, err := pool.Query(ctx, `
		WITH picked AS (
			SELECT event_id
			FROM integration_outbox
			WHERE (status IN ('PENDING','PUBLISH_RETRY_WAIT') OR (status='PROCESSING' AND next_attempt_at <= NOW()))
			  AND next_attempt_at <= NOW()
			ORDER BY created_at
			LIMIT 25
			FOR UPDATE SKIP LOCKED
		)
		UPDATE integration_outbox AS outbox
		SET status='PROCESSING', next_attempt_at=NOW()+INTERVAL '60 seconds'
		FROM picked
		WHERE outbox.event_id=picked.event_id
		RETURNING outbox.event_id,outbox.source_event_id,outbox.event_type,outbox.tenant_id,
		          outbox.company_id,outbox.idempotency_key,outbox.attempt_count,outbox.payload,outbox.created_at`)
	if err != nil {
		log.Printf("claim outbox batch: %v", err)
		return
	}
	var events []outboxEvent
	for rows.Next() {
		var event outboxEvent
		if err := rows.Scan(&event.EventID, &event.SourceEventID, &event.EventType, &event.TenantID,
			&event.CompanyID, &event.Idempotency, &event.AttemptCount, &event.Payload, &event.CreatedAt); err != nil {
			rows.Close()
			log.Printf("scan outbox event: %v", err)
			return
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		log.Printf("read outbox batch: %v", err)
		return
	}
	rows.Close()
	for _, event := range events {
		publishOne(ctx, pool, baseURL, maxAttempts, event)
	}
}

func publishOne(ctx context.Context, pool *pgxpool.Pool, baseURL string, maxAttempts int, event outboxEvent) {
	payload, err := mapOutboxEvent(event)
	if err != nil {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='ADMIN_ACTION_REQUIRED' WHERE event_id=$1`, event.EventID)
		upsertAccountingReference(ctx, pool, event, "REJECTED", "MAPPING_ERROR", err.Error())
		recordAttempt(ctx, pool, event, 0, "MAPPING_ERROR", err.Error())
		return
	}
	body, err := json.Marshal(payload)
	if err != nil {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='ADMIN_ACTION_REQUIRED' WHERE event_id=$1`, event.EventID)
		log.Printf("marshal integration event %s: %v", event.EventID, err)
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/v1/inbound/sales/events", bytesReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", event.Idempotency)
	req.Header.Set("X-Correlation-ID", event.EventID.String())
	req.Header.Set("X-Tenant-ID", event.TenantID.String())
	req.Header.Set("X-Company-ID", event.CompanyID.String())
	httpClient := &http.Client{Timeout: 15 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		recordAttempt(ctx, pool, event, 0, "NETWORK_ERROR", err.Error())
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='RECONCILIATION_REQUIRED' WHERE event_id=$1`, event.EventID)
		upsertAccountingReference(ctx, pool, event, "RECONCILIATION_REQUIRED", "NETWORK_ERROR", err.Error())
		return
	}
	defer resp.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	recordAttempt(ctx, pool, event, resp.StatusCode, eventAttemptCode(resp.StatusCode), string(responseBody))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='SUBMITTED', published_at=NOW() WHERE event_id=$1`, event.EventID)
		upsertAccountingReference(ctx, pool, event, "SUBMITTED", "", "")
		if accountantEventID := responseEventID(responseBody); accountantEventID != "" {
			_, _ = pool.Exec(ctx, `
				UPDATE accounting_references SET accountant_event_id=$2
				WHERE tenant_id=$1 AND company_id=$3 AND source_document_type=$4 AND source_document_id=$5`,
				event.TenantID, accountantEventID, event.CompanyID, event.EventType, sourceDocumentID(event))
		}
		return
	}
	if resp.StatusCode == http.StatusRequestTimeout || resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		classifyRetry(ctx, pool, event, maxAttempts, resp.StatusCode, "RETRYABLE_ERROR", string(responseBody))
		return
	}
	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnprocessableEntity {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='ADMIN_ACTION_REQUIRED', attempt_count=attempt_count+1 WHERE event_id=$1`, event.EventID)
		upsertAccountingReference(ctx, pool, event, "REJECTED", "SEMANTIC_REJECT", string(responseBody))
		return
	}
	_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='ADMIN_ACTION_REQUIRED', attempt_count=attempt_count+1 WHERE event_id=$1`, event.EventID)
	upsertAccountingReference(ctx, pool, event, "REJECTED", "SEMANTIC_REJECT", string(responseBody))
}

func bytesReader(payload []byte) io.Reader {
	return bytes.NewReader(payload)
}

func mapOutboxEvent(event outboxEvent) (integration.InboundWireEvent, error) {
	var sourcePayload any
	if err := json.Unmarshal(event.Payload, &sourcePayload); err != nil {
		return integration.InboundWireEvent{}, fmt.Errorf("decode source payload: %w", err)
	}
	sourceEventID, err := uuid.Parse(event.SourceEventID)
	if err != nil {
		return integration.InboundWireEvent{}, fmt.Errorf("invalid source event id: %w", err)
	}
	var aggregateID uuid.UUID
	if payload, ok := sourcePayload.(map[string]any); ok {
		for _, key := range eventAggregateKeys(event.EventType) {
			if raw, ok := payload[key].(string); ok {
				if id, err := uuid.Parse(raw); err == nil {
					aggregateID = id
					break
				}
			}
		}
	}
	if aggregateID == uuid.Nil {
		return integration.InboundWireEvent{}, fmt.Errorf("source payload does not contain an aggregate id")
	}
	wire, err := integration.MapEvent(integration.SourceEvent{
		EventID: sourceEventID, EventType: event.EventType, TenantID: event.TenantID, CompanyID: event.CompanyID,
		AggregateID: aggregateID, OccurredAt: event.CreatedAt, EffectiveAt: event.CreatedAt, Payload: sourcePayload,
	})
	if err != nil {
		return integration.InboundWireEvent{}, err
	}
	wire.IdempotencyKey = event.Idempotency
	return wire, nil
}

func responseEventID(body []byte) string {
	var response struct {
		EventID           string `json:"event_id"`
		AccountantEventID string `json:"accountant_event_id"`
		ID                string `json:"id"`
	}
	if json.Unmarshal(body, &response) != nil {
		return ""
	}
	if response.AccountantEventID != "" {
		return response.AccountantEventID
	}
	if response.EventID != "" {
		return response.EventID
	}
	return response.ID
}

func eventAggregateKeys(eventType string) []string {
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
	case "AdvanceReceived":
		return []string{"payment_id"}
	default:
		return nil
	}
}

func sourceDocumentID(event outboxEvent) uuid.UUID {
	if payload, err := decodePayload(event.Payload); err == nil {
		for _, key := range eventAggregateKeys(event.EventType) {
			if raw, ok := payload[key].(string); ok {
				if id, err := uuid.Parse(raw); err == nil {
					return id
				}
			}
		}
	}
	return event.EventID
}

func decodePayload(payload []byte) (map[string]any, error) {
	var decoded map[string]any
	err := json.Unmarshal(payload, &decoded)
	return decoded, err
}

func eventAttemptCode(status int) string {
	if status == 0 {
		return "NETWORK_ERROR"
	}
	if status == 400 || status == 422 {
		return "SEMANTIC_REJECT"
	}
	return fmt.Sprintf("HTTP_%d", status)
}

func recordAttempt(ctx context.Context, pool *pgxpool.Pool, event outboxEvent, httpStatus int, code, message string) {
	_, _ = pool.Exec(ctx, `
		INSERT INTO integration_attempts (event_id, attempt_no, http_status, error_code, error_message)
		VALUES ($1,$2,NULLIF($3,0),$4,$5)`,
		event.EventID, event.AttemptCount+1, httpStatus, code, message)
}

func classifyRetry(ctx context.Context, pool *pgxpool.Pool, event outboxEvent, maxAttempts int, httpStatus int, code, message string) {
	attempt := event.AttemptCount + 1
	recordAttempt(ctx, pool, event, httpStatus, code, message)
	if attempt >= maxAttempts {
		_, _ = pool.Exec(ctx, `
			UPDATE integration_outbox
			SET status='DLQ', attempt_count=$2
			WHERE event_id=$1`,
			event.EventID, attempt)
		upsertAccountingReference(ctx, pool, event, "TERMINAL_FAILED", code, message)
		return
	}
	delay := time.Duration(1<<min(attempt-1, 10))*time.Second + time.Duration(rand.Intn(1000))*time.Millisecond
	_, _ = pool.Exec(ctx, `
		UPDATE integration_outbox
		SET status='PUBLISH_RETRY_WAIT', attempt_count=$2, next_attempt_at=NOW()+$3::interval
		WHERE event_id=$1`,
		event.EventID, attempt, fmt.Sprintf("%.3f seconds", delay.Seconds()))
	upsertAccountingReference(ctx, pool, event, "RETRY_WAIT", code, message)
}

func upsertAccountingReference(ctx context.Context, pool *pgxpool.Pool, event outboxEvent, status, errorCode, errorMessage string) {
	documentID := sourceDocumentID(event)
	_, _ = pool.Exec(ctx, `
		INSERT INTO accounting_references
		    (tenant_id,company_id,source_document_type,source_document_id,accountant_event_id,
		     accounting_status,last_sync_at,last_error_code,last_error_message)
		VALUES ($1,$2,$3,$4,$5,$6,NOW(),NULLIF($7,''),NULLIF($8,''))
		ON CONFLICT (tenant_id,company_id,source_document_type,source_document_id)
		DO UPDATE SET accountant_event_id=EXCLUDED.accountant_event_id,
		              accounting_status=EXCLUDED.accounting_status,
		              last_sync_at=EXCLUDED.last_sync_at,
		              last_error_code=EXCLUDED.last_error_code,
		              last_error_message=EXCLUDED.last_error_message`,
		event.TenantID, event.CompanyID, event.EventType, documentID, event.SourceEventID,
		status, errorCode, errorMessage)
}

func statusPollerLoop(ctx context.Context, pool *pgxpool.Pool, baseURL string) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		pollStatuses(ctx, pool, baseURL)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func pollStatuses(ctx context.Context, pool *pgxpool.Pool, baseURL string) {
	rows, err := pool.Query(ctx, `
		SELECT event_id,source_event_id,tenant_id,company_id,event_type,idempotency_key,attempt_count,payload
		FROM integration_outbox
		WHERE status IN ('SUBMITTED','RECEIVED','ACCEPTED','QUEUED','PROCESSING','PARTIALLY_POSTED','RETRY_WAIT','RECONCILIATION_REQUIRED')`)
	if err != nil {
		return
	}
	defer rows.Close()
	var events []outboxEvent
	for rows.Next() {
		var event outboxEvent
		if err := rows.Scan(&event.EventID, &event.SourceEventID, &event.TenantID, &event.CompanyID,
			&event.EventType, &event.Idempotency, &event.AttemptCount, &event.Payload); err != nil {
			rows.Close()
			log.Printf("scan polling event: %v", err)
			return
		}
		events = append(events, event)
	}
	rows.Close()
	for _, event := range events {
		event.PollEventID = event.SourceEventID
		_ = pool.QueryRow(ctx, `
			SELECT accountant_event_id FROM accounting_references
			WHERE tenant_id=$1 AND company_id=$2 AND source_document_type=$3 AND source_document_id=$4`,
			event.TenantID, event.CompanyID, event.EventType, sourceDocumentID(event)).Scan(&event.PollEventID)
		pollOne(ctx, pool, baseURL, event)
	}
}

func pollOne(ctx context.Context, pool *pgxpool.Pool, baseURL string, event outboxEvent) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/v1/inbound/sales/events/"+url.PathEscape(event.PollEventID), nil)
	if err != nil {
		return
	}
	req.Header.Set("X-Correlation-ID", event.EventID.String())
	req.Header.Set("X-Tenant-ID", event.TenantID.String())
	req.Header.Set("X-Company-ID", event.CompanyID.String())
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='PUBLISH_RETRY_WAIT', next_attempt_at=NOW() WHERE event_id=$1`, event.EventID)
		return
	}
	if resp.StatusCode != http.StatusOK {
		return
	}
	var envelope struct {
		Status           string `json:"status"`
		AccountingStatus string `json:"accounting_status"`
		PostingReference string `json:"posting_reference"`
		ErrorCode        string `json:"error_code"`
		ErrorMessage     string `json:"error_message"`
	}
	if json.NewDecoder(resp.Body).Decode(&envelope) != nil {
		return
	}
	status := envelope.AccountingStatus
	if status == "" {
		status = envelope.Status
	}
	switch status {
	case "RECEIVED", "ACCEPTED", "QUEUED", "PROCESSING", "SUBMITTED", "PARTIALLY_POSTED",
		"RETRY_WAIT", "POSTED", "NO_FINANCIAL_IMPACT", "REJECTED", "ENGINE_REJECTED",
		"RECONCILIATION_REQUIRED", "TERMINAL_FAILED":
	default:
		log.Printf("accounting service returned unknown status %q for %s", status, event.EventID)
		return
	}
	switch status {
	case "RECONCILIATION_REQUIRED", "TERMINAL_FAILED":
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='RECONCILIATION_REQUIRED' WHERE event_id=$1`, event.EventID)
	case "POSTED", "NO_FINANCIAL_IMPACT":
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='COMPLETED', published_at=NOW() WHERE event_id=$1`, event.EventID)
	case "REJECTED", "ENGINE_REJECTED":
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status='ADMIN_ACTION_REQUIRED' WHERE event_id=$1`, event.EventID)
	default:
		_, _ = pool.Exec(ctx, `UPDATE integration_outbox SET status=$2 WHERE event_id=$1`, event.EventID, status)
	}
	upsertPolledReference(ctx, pool, event, status, envelope.PostingReference, envelope.ErrorCode, envelope.ErrorMessage)
	updateDocumentAccountingStatus(ctx, pool, event, status)
}

func upsertPolledReference(ctx context.Context, pool *pgxpool.Pool, event outboxEvent, status, postingRef, errorCode, errorMessage string) {
	documentID := sourceDocumentID(event)
	_, _ = pool.Exec(ctx, `
		INSERT INTO accounting_references
		    (tenant_id,company_id,source_document_type,source_document_id,accountant_event_id,
		     accounting_status,posting_reference,last_sync_at,last_error_code,last_error_message)
		VALUES ($1,$2,$3,$4,$5,$6,NULLIF($7,''),NOW(),NULLIF($8,''),NULLIF($9,''))
		ON CONFLICT (tenant_id,company_id,source_document_type,source_document_id)
		DO UPDATE SET accountant_event_id=EXCLUDED.accountant_event_id,
		              accounting_status=EXCLUDED.accounting_status,
		              posting_reference=COALESCE(EXCLUDED.posting_reference,accounting_references.posting_reference),
		              last_sync_at=NOW(),last_error_code=EXCLUDED.last_error_code,last_error_message=EXCLUDED.last_error_message`,
		event.TenantID, event.CompanyID, event.EventType, documentID, event.PollEventID,
		status, postingRef, errorCode, errorMessage)
}

func creditSyncLoop(ctx context.Context, pool *pgxpool.Pool) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		syncCreditExposure(ctx, pool, os.Getenv("ACCOUNTANT_INTEGRATION_URL"))
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type creditExposureResponse struct {
	TenantID          uuid.UUID `json:"tenant_id"`
	CompanyID         uuid.UUID `json:"company_id"`
	CustomerRef       string    `json:"customer_ref"`
	Currency          string    `json:"currency"`
	OpenARBalance     string    `json:"open_ar_balance"`
	OverdueAmount     string    `json:"overdue_amount"`
	OldestOverdueDays int       `json:"oldest_overdue_days"`
	AsOf              time.Time `json:"as_of"`
	SourceSequence    int64     `json:"source_sequence"`
}

func syncCreditExposure(ctx context.Context, pool *pgxpool.Pool, baseURL string) {
	if baseURL == "" {
		return
	}
	rows, err := pool.Query(ctx, `
			SELECT DISTINCT tenant_id,company_id,customer_ref
			FROM customers WHERE status='Active'`)
	if err != nil {
		log.Printf("list credit exposure customers: %v", err)
		return
	}
	type customerScope struct {
		tenantID    uuid.UUID
		companyID   uuid.UUID
		customerRef string
	}
	var customers []customerScope
	for rows.Next() {
		var customer customerScope
		if err := rows.Scan(&customer.tenantID, &customer.companyID, &customer.customerRef); err != nil {
			rows.Close()
			log.Printf("scan credit exposure customer: %v", err)
			return
		}
		customers = append(customers, customer)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		log.Printf("read credit exposure customers: %v", err)
		return
	}
	rows.Close()
	client := &http.Client{Timeout: 15 * time.Second}
	for _, customer := range customers {
		endpoint := baseURL + "/v1/outbound/customers/" + url.PathEscape(customer.customerRef) + "/exposure"
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
		if err != nil {
			log.Printf("build credit exposure request: %v", err)
			continue
		}
		req.Header.Set("X-Tenant-ID", customer.tenantID.String())
		req.Header.Set("X-Company-ID", customer.companyID.String())
		resp, err := client.Do(req)
		if err != nil {
			log.Printf("fetch credit exposure for customer %s: %v", customer.customerRef, err)
			continue
		}
		var exposure creditExposureResponse
		decodeErr := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&exposure)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			log.Printf("fetch credit exposure for customer %s returned HTTP %d", customer.customerRef, resp.StatusCode)
			continue
		}
		if decodeErr != nil {
			log.Printf("decode credit exposure for customer %s: %v", customer.customerRef, decodeErr)
			continue
		}
		if exposure.TenantID != customer.tenantID || exposure.CompanyID != customer.companyID ||
			exposure.CustomerRef != customer.customerRef || exposure.Currency == "" ||
			exposure.OldestOverdueDays < 0 || exposure.SourceSequence <= 0 ||
			exposure.AsOf.IsZero() || exposure.AsOf.After(time.Now().Add(time.Minute)) {
			log.Printf("invalid credit exposure scope or values for customer %s", customer.customerRef)
			continue
		}
		if _, err := decimal.NewFromString(exposure.OpenARBalance); err != nil {
			log.Printf("invalid open_ar_balance for customer %s: %v", customer.customerRef, err)
			continue
		}
		if _, err := decimal.NewFromString(exposure.OverdueAmount); err != nil {
			log.Printf("invalid overdue_amount for customer %s: %v", customer.customerRef, err)
			continue
		}
		result, err := pool.Exec(ctx, `
				INSERT INTO credit_exposure_snapshots
				    (tenant_id,company_id,customer_ref,currency,open_ar_balance,overdue_amount,oldest_overdue_days,
				     as_of,source_sequence,synced_at,expires_at)
				VALUES ($1,$2,$3,$4,$5::numeric,$6::numeric,$7,$8,$9,NOW(),$8+INTERVAL '15 minutes')
				ON CONFLICT (tenant_id,company_id,customer_ref,currency)
				DO UPDATE SET open_ar_balance=EXCLUDED.open_ar_balance,overdue_amount=EXCLUDED.overdue_amount,
				              oldest_overdue_days=EXCLUDED.oldest_overdue_days,as_of=EXCLUDED.as_of,
				              source_sequence=EXCLUDED.source_sequence,synced_at=NOW(),expires_at=EXCLUDED.expires_at
				WHERE EXCLUDED.as_of > credit_exposure_snapshots.as_of
				  AND EXCLUDED.source_sequence > credit_exposure_snapshots.source_sequence`,
			customer.tenantID, customer.companyID, customer.customerRef, exposure.Currency,
			exposure.OpenARBalance, exposure.OverdueAmount, exposure.OldestOverdueDays,
			exposure.AsOf, exposure.SourceSequence)
		if err != nil {
			log.Printf("store credit exposure for customer %s: %v", customer.customerRef, err)
			continue
		}
		if result.RowsAffected() == 0 {
			log.Printf("ignored stale credit exposure for customer %s", customer.customerRef)
		}
	}
}

func updateDocumentAccountingStatus(ctx context.Context, pool *pgxpool.Pool, event outboxEvent, status string) {
	localStatus := "PENDING"
	switch status {
	case "POSTED", "NO_FINANCIAL_IMPACT":
		localStatus = "POSTED"
	case "PARTIALLY_POSTED":
		localStatus = "PARTIALLY_POSTED"
	case "RECONCILIATION_REQUIRED", "TERMINAL_FAILED":
		localStatus = "RECONCILIATION_REQUIRED"
	default:
		return
	}
	var table string
	switch event.EventType {
	case "InvoiceCommercialPosted":
		table = "sales_invoices"
	case "CreditNoteIssued":
		table = "credit_notes"
	case "DebitNoteIssued":
		table = "debit_notes"
	default:
		return
	}
	query := fmt.Sprintf("UPDATE %s SET accounting_status=$1 WHERE tenant_id=$2 AND company_id=$3 AND id=$4", table)
	if _, err := pool.Exec(ctx, query, localStatus, event.TenantID, event.CompanyID, sourceDocumentID(event)); err != nil {
		log.Printf("update %s accounting status: %v", table, err)
	}
}
