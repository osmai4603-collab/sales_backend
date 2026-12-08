package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type Event struct {
	EventID     uuid.UUID
	Type        string
	TenantID    uuid.UUID
	CompanyID   uuid.UUID
	AggregateID uuid.UUID
	Payload     any
}

type EventBus interface {
	PublishWithinTx(ctx context.Context, tx db.Tx, events ...Event) error
}

type Handler func(ctx context.Context, tx db.Tx, event Event) error

type HandlerRegistrar interface {
	RegisterHandler(eventType string, handler Handler) error
}

type OutboxEventBus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

func New() *OutboxEventBus {
	return &OutboxEventBus{handlers: make(map[string][]Handler)}
}

func (b *OutboxEventBus) RegisterHandler(eventType string, handler Handler) error {
	if eventType == "" || handler == nil {
		return fmt.Errorf("event type and handler are required")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
	return nil
}

func (b *OutboxEventBus) PublishWithinTx(ctx context.Context, tx db.Tx, events ...Event) error {
	for _, event := range events {
		b.mu.RLock()
		handlers := append([]Handler(nil), b.handlers[event.Type]...)
		b.mu.RUnlock()
		for _, handler := range handlers {
			if err := handler(ctx, tx, event); err != nil {
				return fmt.Errorf("handle internal event %q: %w", event.Type, err)
			}
		}
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			return fmt.Errorf("marshal event %q: %w", event.Type, err)
		}
		if event.EventID == uuid.Nil {
			event.EventID = uuid.New()
		}
		if event.AggregateID == uuid.Nil {
			event.AggregateID = event.EventID
		}
		tenant := event.TenantID.String()
		company := event.CompanyID.String()
		if event.TenantID == uuid.Nil || event.CompanyID == uuid.Nil {
			var envelope map[string]any
			if err := json.Unmarshal(payload, &envelope); err == nil {
				if event.TenantID == uuid.Nil {
					if raw, ok := envelope["tenant_id"].(string); ok {
						event.TenantID, _ = uuid.Parse(raw)
					}
				}
				if event.CompanyID == uuid.Nil {
					if raw, ok := envelope["company_id"].(string); ok {
						event.CompanyID, _ = uuid.Parse(raw)
					}
				}
			}
		}
		if event.TenantID == uuid.Nil || event.CompanyID == uuid.Nil {
			return fmt.Errorf("event %q: tenant_id and company_id are required", event.Type)
		}
		tenant = event.TenantID.String()
		company = event.CompanyID.String()
		orderingKey := fmt.Sprintf("%s:%s:sales:%s", tenant, company, event.AggregateID)
		idempotencyKey := fmt.Sprintf("sales:%s:%s:%s:%s:v1", tenant, company, event.Type, event.EventID)
		wirePayload := payload
		if isIntegrationEvent(event.Type) {
			if _, err := tx.Exec(ctx,
				`INSERT INTO integration_outbox
			    (source_event_id, event_type, schema_version, tenant_id, company_id, idempotency_key, ordering_key, payload, status, attempt_count, next_attempt_at)
			 VALUES ($1,$2,'1.0',$3,$4,$5,$6,$7,'PENDING',0,NOW())
			 ON CONFLICT (source_event_id) DO NOTHING`,
				event.EventID.String(), event.Type, event.TenantID, event.CompanyID,
				idempotencyKey, strings.TrimSpace(orderingKey), wirePayload,
			); err != nil {
				return fmt.Errorf("insert integration outbox event %q: %w", event.Type, err)
			}
		}
		if _, err := tx.Exec(ctx, `
			WITH marked AS (
				INSERT INTO processed_reporting_events (event_id)
				VALUES ($1)
				ON CONFLICT (event_id) DO NOTHING
				RETURNING event_id
			)
			INSERT INTO sales_report_projections
			    (event_id, event_type, tenant_id, company_id, aggregate_id, projection_type, metric_date, status, amount, quantity, payload)
			SELECT $1, $2, $3, $4, $5, $6, CURRENT_DATE,
			       COALESCE($7, NULL),
			       COALESCE(NULLIF($8,'')::numeric,0),
			       COALESCE(NULLIF($9,'')::numeric,0),
			       $10::jsonb
			FROM marked`,
			event.EventID, event.Type, event.TenantID, event.CompanyID, event.AggregateID,
			event.Type, projectionStatus(payload), projectionAmount(payload), projectionQuantity(payload), payload,
		); err != nil {
			return fmt.Errorf("insert sales report projection event %q: %w", event.Type, err)
		}
	}
	return nil
}

func isIntegrationEvent(eventType string) bool {
	switch eventType {
	case "OrderConfirmed", "DeliveryCompleted", "InvoiceCommercialPosted",
		"CreditNoteIssued", "DebitNoteIssued", "AdvanceReceived", "CustomerPaymentRecorded", "SalesRefundIssued":
		return true
	default:
		return false
	}
}

func projectionStatus(payload []byte) *string {
	var value map[string]any
	if json.Unmarshal(payload, &value) != nil {
		return nil
	}
	for _, key := range []string{"status", "commercial_status"} {
		if raw, ok := value[key].(string); ok && raw != "" {
			return &raw
		}
	}
	return nil
}

func projectionAmount(payload []byte) string {
	var value map[string]any
	if json.Unmarshal(payload, &value) != nil {
		return "0"
	}
	for _, key := range []string{"total", "amount", "Total", "Amount"} {
		if raw, ok := value[key]; ok {
			return fmt.Sprint(raw)
		}
	}
	if totals, ok := value["totals"].(map[string]any); ok {
		if raw, ok := totals["total"]; ok {
			return fmt.Sprint(raw)
		}
	}
	return "0"
}

func projectionQuantity(payload []byte) string {
	var value map[string]any
	if json.Unmarshal(payload, &value) != nil {
		return "0"
	}
	lines, ok := value["lines"].([]any)
	if !ok {
		return "0"
	}
	total := decimal.Zero
	for _, rawLine := range lines {
		line, ok := rawLine.(map[string]any)
		if !ok {
			continue
		}
		for _, key := range []string{"quantity", "ordered_quantity", "delivered_quantity"} {
			if raw, ok := line[key]; ok {
				if quantity, err := decimal.NewFromString(fmt.Sprint(raw)); err == nil {
					total = total.Add(quantity)
				}
				break
			}
		}
	}
	return total.String()
}
