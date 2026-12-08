// Package integration provides the anti-corruption layer and outbound reconciliation.
package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/internal/acl"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/reconciler"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
)

type SourceEvent struct {
	EventID     uuid.UUID
	EventType   string
	TenantID    uuid.UUID
	CompanyID   uuid.UUID
	AggregateID uuid.UUID
	OccurredAt  time.Time
	EffectiveAt time.Time
	Payload     any
}

type InboundWireEvent = acl.InboundWireEvent

type OutboxEvent = reconciler.OutboxEvent

func MapOutboxEvent(event OutboxEvent) (InboundWireEvent, error) {
	return reconciler.MapOutboxEvent(event)
}

func ClassifyPublisherStatus(status int) string {
	return reconciler.ClassifyPublisherStatus(status)
}

func IsKnownAccountingStatus(status string) bool {
	return reconciler.IsKnownAccountingStatus(status)
}

var (
	ErrInvalidEvent = errors.New("invalid integration event")
)

func MapEvent(event SourceEvent) (InboundWireEvent, error) {
	if event.EventID == uuid.Nil {
		event.EventID = uuid.New()
	}
	if event.OccurredAt.IsZero() {
		return InboundWireEvent{}, fmt.Errorf("%w: occurred_at is required", ErrInvalidEvent)
	}
	if event.EffectiveAt.IsZero() {
		event.EffectiveAt = event.OccurredAt
	}
	return acl.MapEvent(acl.SourceEvent{
		EventID: event.EventID, EventType: event.EventType, TenantID: event.TenantID,
		CompanyID: event.CompanyID, AggregateID: event.AggregateID,
		OccurredAt: event.OccurredAt, EffectiveAt: event.EffectiveAt, Payload: event.Payload,
	})
}

type OutboxStore interface {
	EnqueueWithinTx(ctx context.Context, tx db.Tx, event InboundWireEvent) error
}

func NewOutboxStore() OutboxStore {
	return outboxStore{}
}

type outboxStore struct{}

func (outboxStore) EnqueueWithinTx(ctx context.Context, tx db.Tx, event InboundWireEvent) error {
	if event.EventType == "" || event.TenantID == "" || event.CompanyID == "" ||
		event.SourceEventID == "" || event.IdempotencyKey == "" || event.OrderingKey == "" {
		return fmt.Errorf("%w: required outbox fields are missing", ErrInvalidEvent)
	}
	payload, err := marshalPayload(event)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO integration_outbox
		    (source_event_id, event_type, schema_version, tenant_id, company_id,
		     idempotency_key, ordering_key, payload, status, attempt_count, next_attempt_at)
		VALUES ($1,$2,$3,$4::uuid,$5::uuid,$6,$7,$8::jsonb,'PENDING',0,NOW())
		ON CONFLICT (source_event_id) DO NOTHING`,
		event.SourceEventID, event.EventType, event.SchemaVersion, event.TenantID, event.CompanyID,
		event.IdempotencyKey, event.OrderingKey, payload,
	)
	if err != nil {
		return fmt.Errorf("enqueue integration outbox: %w", err)
	}
	return nil
}

func marshalPayload(event InboundWireEvent) ([]byte, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("marshal integration event: %w", err)
	}
	return payload, nil
}

// RegisterOutboxSubscriber makes integration responsible for deciding which
// internal domain events become accountant integration outbox events.
func RegisterOutboxSubscriber(registrar eventbus.HandlerRegistrar) error {
	store := NewOutboxStore()
	for _, eventType := range acl.EventTypes() {
		eventType := eventType
		if err := registrar.RegisterHandler(eventType, func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
			mapped, err := MapEvent(SourceEvent{
				EventID: event.EventID, EventType: event.Type, TenantID: event.TenantID,
				CompanyID: event.CompanyID, AggregateID: event.AggregateID,
				OccurredAt: time.Now().UTC(), EffectiveAt: time.Now().UTC(), Payload: event.Payload,
			})
			if err != nil {
				return err
			}
			return store.EnqueueWithinTx(ctx, tx, mapped)
		}); err != nil {
			return err
		}
	}
	return nil
}
