package projections

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

func RunWorker(ctx context.Context, dbq db.Querier) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		processed, err := ProcessNext(ctx, dbq)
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

type ProjectionEvent struct {
	EventID     uuid.UUID
	EventType   string
	TenantID    uuid.UUID
	CompanyID   uuid.UUID
	AggregateID uuid.UUID
	Payload     json.RawMessage
}

func ApplyProjection(ctx context.Context, dbq db.Querier, event ProjectionEvent) error {
	if event.EventID == uuid.Nil || event.TenantID == uuid.Nil || event.CompanyID == uuid.Nil {
		return fmt.Errorf("projection event scope is incomplete")
	}
	tx, err := dbq.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := ApplyProjectionTx(ctx, tx, event); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func ApplyProjectionTx(ctx context.Context, tx db.Tx, event ProjectionEvent) error {
	tag, err := tx.Exec(ctx, `
		INSERT INTO processed_reporting_events (event_id)
		VALUES ($1) ON CONFLICT (event_id) DO NOTHING`, event.EventID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	amount, quantity, status, err := Metrics(event.Payload)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO sales_report_projections
		    (event_id,event_type,tenant_id,company_id,aggregate_id,projection_type,metric_date,status,amount,quantity,payload)
		VALUES ($1,$2,$3,$4,$5,$2,CURRENT_DATE,$6,$7::numeric,$8::numeric,$9::jsonb)`,
		event.EventID, event.EventType, event.TenantID, event.CompanyID, event.AggregateID,
		status, amount, quantity, event.Payload)
	return err
}

func EnqueueHandler(ctx context.Context, tx db.Tx, event eventbus.Event) error {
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

func RegisterHandlers(registrar eventbus.HandlerRegistrar) error {
	if registrar == nil {
		return fmt.Errorf("event handler registrar is required")
	}
	types := []string{
		"OrderConfirmed", "DeliveryRecorded", "DeliveryCompleted", "OrderFulfillmentCompleted",
		"InvoiceCommercialPosted", "CustomerPaymentRecorded", "AdvanceReceived", "SalesRefundIssued",
		"CreditNoteIssued", "DebitNoteIssued", "ReturnApproved", "ReturnInspected", "ReturnCompleted",
		"ReturnRejected",
	}
	for _, eventType := range types {
		if err := registrar.RegisterHandler(eventType, EnqueueHandler); err != nil {
			return fmt.Errorf("register reporting outbox for %s: %w", eventType, err)
		}
	}
	return nil
}

const maxAttempts = 10

func ProcessNext(ctx context.Context, dbq db.Querier) (bool, error) {
	tx, err := dbq.Begin(ctx)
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
	if err := ApplyProjectionTx(ctx, tx, event); err != nil {
		if rollbackErr := tx.Rollback(ctx); rollbackErr != nil {
			return true, fmt.Errorf("apply projection %s: %w (rollback: %v)", event.EventID, err, rollbackErr)
		}
		if retryErr := scheduleRetry(ctx, dbq, event.EventID, err); retryErr != nil {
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

func scheduleRetry(ctx context.Context, dbq db.Querier, eventID uuid.UUID, cause error) error {
	_, err := dbq.Exec(ctx, `
		UPDATE sales_reporting_outbox
		SET attempt_count=attempt_count+1,
		    next_attempt_at=NOW()+LEAST(POWER(2,LEAST(attempt_count,8))*INTERVAL '1 second',INTERVAL '5 minutes'),
		    status=CASE WHEN attempt_count+1 >= $2 THEN 'DEAD_LETTER' ELSE 'PENDING' END,
		    last_error=LEFT($3,1000)
		WHERE event_id=$1`, eventID, maxAttempts, cause.Error())
	if err != nil {
		return fmt.Errorf("schedule retry for sales reporting event %s: %w", eventID, err)
	}
	return nil
}

func Metrics(payload []byte) (string, string, *string, error) {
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
