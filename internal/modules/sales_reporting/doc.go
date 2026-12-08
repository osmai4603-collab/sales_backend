// Package sales_reporting owns asynchronous sales read models and reporting queries.
package sales_reporting

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type ReportingQueries struct {
	Pool *pgxpool.Pool
}

type SalesSummary struct {
	TenantID    uuid.UUID `json:"tenant_id"`
	CompanyID   uuid.UUID `json:"company_id"`
	Amount      string    `json:"amount"`
	Quantity    string    `json:"quantity"`
	Operational bool      `json:"operational"`
	FromDate    string    `json:"from_date"`
	ToDate      string    `json:"to_date"`
}

type FulfillmentBacklog struct {
	TenantID          uuid.UUID `json:"tenant_id"`
	CompanyID         uuid.UUID `json:"company_id"`
	PendingDeliveries int       `json:"pending_deliveries"`
	PendingInvoices   int       `json:"pending_invoices"`
	Operational       bool      `json:"operational"`
}

type CommercialAging struct {
	TenantID    uuid.UUID `json:"tenant_id"`
	CompanyID   uuid.UUID `json:"company_id"`
	InvoiceID   uuid.UUID `json:"invoice_id"`
	OpenAmount  string    `json:"open_amount"`
	AsOf        string    `json:"as_of"`
	AgeDays     int       `json:"age_days"`
	Operational bool      `json:"operational"`
	Source      string    `json:"source"`
}

func (q ReportingQueries) GetSalesSummary(ctx context.Context, tenantID, companyID uuid.UUID, from, to string) (SalesSummary, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return SalesSummary{}, fmt.Errorf("tenant_id and company_id are required")
	}
	if from == "" || to == "" || from > to {
		return SalesSummary{}, fmt.Errorf("valid from and to dates are required")
	}
	var amount, quantity string
	err := q.Pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount)::text,'0'), COALESCE(SUM(quantity)::text,'0')
		FROM sales_report_projections
		WHERE tenant_id=$1 AND company_id=$2 AND projection_type='InvoiceCommercialPosted'
		  AND metric_date BETWEEN $3::date AND $4::date`,
		tenantID, companyID, from, to).Scan(&amount, &quantity)
	if err != nil {
		return SalesSummary{}, err
	}
	return SalesSummary{TenantID: tenantID, CompanyID: companyID, Amount: amount, Quantity: quantity,
		Operational: true, FromDate: from, ToDate: to}, nil
}

func (q ReportingQueries) GetFulfillmentBacklog(ctx context.Context, tenantID, companyID uuid.UUID) (FulfillmentBacklog, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return FulfillmentBacklog{}, fmt.Errorf("tenant_id and company_id are required")
	}
	var deliveries, invoices int
	err := q.Pool.QueryRow(ctx, `
		WITH confirmed_orders AS (
			SELECT DISTINCT aggregate_id
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2
			  AND projection_type='OrderConfirmed' AND aggregate_id IS NOT NULL
		)
		SELECT
		  COUNT(*) FILTER (WHERE NOT EXISTS (
			SELECT 1 FROM sales_report_projections completed
			WHERE completed.tenant_id=$1 AND completed.company_id=$2
			  AND completed.projection_type='OrderFulfillmentCompleted'
			  AND completed.aggregate_id=confirmed_orders.aggregate_id
		  )),
		  COUNT(*) FILTER (WHERE NOT EXISTS (
			SELECT 1 FROM sales_report_projections invoiced
			WHERE invoiced.tenant_id=$1 AND invoiced.company_id=$2
			  AND invoiced.projection_type='InvoiceCommercialPosted'
			  AND invoiced.payload->>'order_id'=confirmed_orders.aggregate_id::text
		  ))
		FROM confirmed_orders`, tenantID, companyID).Scan(&deliveries, &invoices)
	if err != nil {
		return FulfillmentBacklog{}, err
	}
	return FulfillmentBacklog{TenantID: tenantID, CompanyID: companyID,
		PendingDeliveries: deliveries, PendingInvoices: invoices, Operational: true}, nil
}

func (q ReportingQueries) GetCommercialAging(ctx context.Context, tenantID, companyID uuid.UUID, page, pageSize int) ([]CommercialAging, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return nil, fmt.Errorf("tenant_id and company_id are required")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	rows, err := q.Pool.Query(ctx, `
		WITH invoices AS (
			SELECT aggregate_id AS invoice_id, amount, metric_date, created_at
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2
			  AND projection_type='InvoiceCommercialPosted' AND aggregate_id IS NOT NULL
		),
		payments AS (
			SELECT payload->>'invoice_id' AS invoice_id, SUM(amount) AS amount
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2 AND projection_type='CustomerPaymentRecorded'
			GROUP BY payload->>'invoice_id'
		),
		credits AS (
			SELECT payload->>'original_invoice_id' AS invoice_id, SUM(amount) AS amount
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2 AND projection_type='CreditNoteIssued'
			GROUP BY payload->>'original_invoice_id'
		),
		debits AS (
			SELECT payload->>'original_invoice_id' AS invoice_id, SUM(amount) AS amount
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2 AND projection_type='DebitNoteIssued'
			GROUP BY payload->>'original_invoice_id'
		)
		SELECT invoices.invoice_id,
		       (invoices.amount-COALESCE(payments.amount,0)-COALESCE(credits.amount,0)+COALESCE(debits.amount,0))::text,
		       invoices.created_at::text,
		       GREATEST(CURRENT_DATE-invoices.metric_date,0)
		FROM invoices
		LEFT JOIN payments ON payments.invoice_id=invoices.invoice_id::text
		LEFT JOIN credits ON credits.invoice_id=invoices.invoice_id::text
		LEFT JOIN debits ON debits.invoice_id=invoices.invoice_id::text
		WHERE invoices.amount-COALESCE(payments.amount,0)-COALESCE(credits.amount,0)+COALESCE(debits.amount,0)>0
		ORDER BY invoices.metric_date,invoices.created_at
		LIMIT $3 OFFSET $4`, tenantID, companyID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]CommercialAging, 0)
	for rows.Next() {
		var item CommercialAging
		if err := rows.Scan(&item.InvoiceID, &item.OpenAmount, &item.AsOf, &item.AgeDays); err != nil {
			return nil, err
		}
		item.TenantID, item.CompanyID = tenantID, companyID
		item.Source = "sales_report_projections"
		item.Operational = true
		result = append(result, item)
	}
	return result, rows.Err()
}

type ProjectionEvent struct {
	EventID     uuid.UUID
	EventType   string
	TenantID    uuid.UUID
	CompanyID   uuid.UUID
	AggregateID uuid.UUID
	Payload     json.RawMessage
}

func ApplyProjection(ctx context.Context, pool *pgxpool.Pool, event ProjectionEvent) error {
	if event.EventID == uuid.Nil || event.TenantID == uuid.Nil || event.CompanyID == uuid.Nil {
		return fmt.Errorf("projection event scope is incomplete")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := applyProjectionTx(ctx, tx, event); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func applyProjectionTx(ctx context.Context, tx db.Tx, event ProjectionEvent) error {
	tag, err := tx.Exec(ctx, `
		INSERT INTO processed_reporting_events (event_id)
		VALUES ($1) ON CONFLICT (event_id) DO NOTHING`, event.EventID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	amount, quantity, status, err := projectionMetrics(event.Payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO sales_report_projections
		    (event_id,event_type,tenant_id,company_id,aggregate_id,projection_type,metric_date,status,amount,quantity,payload)
		VALUES ($1,$2,$3,$4,$5,$2,CURRENT_DATE,$6,$7::numeric,$8::numeric,$9::jsonb)`,
		event.EventID, event.EventType, event.TenantID, event.CompanyID, event.AggregateID,
		status, amount, quantity, event.Payload)
	if err != nil {
		return err
	}
	return nil
}

func enqueueProjectionHandler(ctx context.Context, tx db.Tx, event eventbus.Event) error {
	if event.EventID == uuid.Nil || event.TenantID == uuid.Nil || event.CompanyID == uuid.Nil {
		return fmt.Errorf("reporting event scope is incomplete")
	}
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal reporting event %s: %w", event.Type, err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO sales_reporting_outbox (event_id,event_type,tenant_id,company_id,aggregate_id,payload)
		VALUES ($1,$2,$3,$4,$5,$6::jsonb)
		ON CONFLICT (event_id) DO NOTHING`,
		event.EventID, event.Type, event.TenantID, event.CompanyID, event.AggregateID, payload)
	if err != nil {
		return fmt.Errorf("enqueue sales reporting event %s: %w", event.Type, err)
	}
	return nil
}

func RegisterProjectionHandlers(registrar eventbus.HandlerRegistrar) error {
	if registrar == nil {
		return fmt.Errorf("event handler registrar is required")
	}
	for _, eventType := range projectionEventTypes() {
		if err := registrar.RegisterHandler(eventType, enqueueProjectionHandler); err != nil {
			return fmt.Errorf("register reporting outbox for %s: %w", eventType, err)
		}
	}
	return nil
}

func projectionEventTypes() []string {
	return []string{
		"OrderConfirmed", "DeliveryRecorded", "DeliveryCompleted", "OrderFulfillmentCompleted",
		"InvoiceCommercialPosted", "CustomerPaymentRecorded", "AdvanceReceived", "SalesRefundIssued",
		"CreditNoteIssued", "DebitNoteIssued", "ReturnApproved", "ReturnInspected", "ReturnCompleted",
		"ReturnRejected",
	}
}

const (
	projectionWorkerPollInterval = time.Second
	projectionMaxAttempts        = 10
)

// RunProjectionWorker applies read-model projections independently of business transactions.
func RunProjectionWorker(ctx context.Context, pool *pgxpool.Pool) {
	ticker := time.NewTicker(projectionWorkerPollInterval)
	defer ticker.Stop()
	for {
		processed, err := processNextProjection(ctx, pool)
		if err != nil {
			log.Printf("process sales reporting outbox: %v", err)
		}
		if processed && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func processNextProjection(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin projection transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var event ProjectionEvent
	rows, err := tx.Query(ctx, `
		SELECT event_id,event_type,tenant_id,company_id,aggregate_id,payload
		FROM sales_reporting_outbox
		WHERE status='PENDING' AND next_attempt_at <= NOW()
		ORDER BY created_at
		LIMIT 1
		FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return false, fmt.Errorf("claim sales reporting event: %w", err)
	}
	if !rows.Next() {
		err := rows.Err()
		rows.Close()
		if err != nil {
			return false, fmt.Errorf("read sales reporting event: %w", err)
		}
		return false, nil
	}
	err = rows.Scan(&event.EventID, &event.EventType, &event.TenantID, &event.CompanyID, &event.AggregateID, &event.Payload)
	rows.Close()
	if err != nil {
		return false, fmt.Errorf("scan sales reporting event: %w", err)
	}
	if err := applyProjectionTx(ctx, tx, event); err != nil {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
			return true, fmt.Errorf("apply projection %s: %w (rollback: %v)", event.EventID, err, rollbackErr)
		}
		if retryErr := scheduleProjectionRetry(ctx, pool, event.EventID, err); retryErr != nil {
			return true, fmt.Errorf("apply projection %s: %w; %v", event.EventID, err, retryErr)
		}
		return true, fmt.Errorf("apply projection %s: %w", event.EventID, err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM sales_reporting_outbox WHERE event_id=$1`, event.EventID); err != nil {
		return true, fmt.Errorf("remove processed reporting event %s: %w", event.EventID, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return true, fmt.Errorf("commit projection %s: %w", event.EventID, err)
	}
	return true, nil
}

func scheduleProjectionRetry(ctx context.Context, pool *pgxpool.Pool, eventID uuid.UUID, cause error) error {
	_, err := pool.Exec(ctx, `
		UPDATE sales_reporting_outbox
		SET attempt_count=attempt_count+1,
		    next_attempt_at=NOW()+LEAST(POWER(2,LEAST(attempt_count,8))*INTERVAL '1 second',INTERVAL '5 minutes'),
		    status=CASE WHEN attempt_count+1 >= $2 THEN 'DEAD_LETTER' ELSE 'PENDING' END,
		    last_error=LEFT($3,1000)
		WHERE event_id=$1`, eventID, projectionMaxAttempts, cause.Error())
	if err != nil {
		return fmt.Errorf("schedule retry for sales reporting event %s: %w", eventID, err)
	}
	return nil
}

func projectionMetrics(payload []byte) (string, string, *string, error) {
	var value map[string]any
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return "", "", nil, err
	}
	amountValue := value["total"]
	if amountValue == nil {
		amountValue = value["amount"]
	}
	if totals, ok := value["totals"].(map[string]any); ok && totals["total"] != nil {
		amountValue = totals["total"]
	}
	amount, err := decimalValue(amountValue)
	if err != nil {
		return "", "", nil, err
	}
	quantity := decimal.Zero
	lines, _ := value["lines"].([]any)
	for _, rawLine := range lines {
		line, ok := rawLine.(map[string]any)
		if !ok {
			continue
		}
		for _, key := range []string{"quantity", "ordered_quantity", "delivered_quantity"} {
			if raw := line[key]; raw != nil {
				part, err := decimalValue(raw)
				if err != nil {
					return "", "", nil, err
				}
				quantity = quantity.Add(part)
				break
			}
		}
	}
	var status *string
	for _, key := range []string{"status", "commercial_status", "fulfillment_status"} {
		if raw, ok := value[key].(string); ok && raw != "" {
			status = &raw
			break
		}
	}
	return amount.String(), quantity.String(), status, nil
}

func decimalValue(value any) (decimal.Decimal, error) {
	if value == nil {
		return decimal.Zero, nil
	}
	var raw string
	switch typed := value.(type) {
	case string:
		raw = typed
	case json.Number:
		raw = typed.String()
	default:
		return decimal.Zero, fmt.Errorf("financial metric must be a decimal string or number")
	}
	parsed, err := decimal.NewFromString(raw)
	if err != nil {
		return decimal.Zero, fmt.Errorf("parse decimal metric %q: %w", raw, err)
	}
	return parsed, nil
}
