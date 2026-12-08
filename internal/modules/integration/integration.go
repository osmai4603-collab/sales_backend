package integration

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/internal/acl"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/internal/outbox"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/internal/reconciler"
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
type WorkerConfig = reconciler.Config
type Metrics = reconciler.Metrics
type OutboxStore = outbox.Store

var ErrInvalidEvent = outbox.ErrInvalidEvent

type MetricsReader interface {
	ReadMetrics(ctx context.Context) (Metrics, error)
}

type metricsReader struct {
	dbq db.Querier
}

func NewMetricsReader(dbq db.Querier) MetricsReader {
	return metricsReader{dbq: dbq}
}

func (reader metricsReader) ReadMetrics(ctx context.Context) (Metrics, error) {
	if reader.dbq == nil {
		return Metrics{}, fmt.Errorf("integration metrics database is not configured")
	}
	return reconciler.ReadMetrics(ctx, reader.dbq)
}

func ReadMetrics(ctx context.Context, dbq db.Querier) (Metrics, error) {
	if dbq == nil {
		return Metrics{}, fmt.Errorf("integration metrics database is not configured")
	}
	return reconciler.ReadMetrics(ctx, dbq)
}

func NewOutboxStore() OutboxStore {
	return outbox.NewStore()
}

func RegisterOutboxSubscriber(registrar eventbus.HandlerRegistrar) error {
	return outbox.RegisterSubscriber(registrar)
}

func MapEvent(event SourceEvent) (InboundWireEvent, error) {
	return outbox.MapEvent(outbox.SourceEvent{
		EventID: event.EventID, EventType: event.EventType, TenantID: event.TenantID,
		CompanyID: event.CompanyID, AggregateID: event.AggregateID,
		OccurredAt: event.OccurredAt, EffectiveAt: event.EffectiveAt, Payload: event.Payload,
	})
}

func MapOutboxEvent(event OutboxEvent) (InboundWireEvent, error) {
	return reconciler.MapOutboxEvent(event)
}

func ClassifyPublisherStatus(status int) string {
	return reconciler.ClassifyPublisherStatus(status)
}

func IsKnownAccountingStatus(status string) bool {
	return reconciler.IsKnownAccountingStatus(status)
}

func RunWorker(ctx context.Context, dbq db.Querier, config WorkerConfig, wg *sync.WaitGroup) {
	reconciler.Run(ctx, dbq, config, wg)
}

func Reconcile(ctx context.Context, dbq db.Querier) (int64, error) {
	return reconciler.Reconcile(ctx, dbq)
}

func ReplayDLQ(ctx context.Context, dbq db.Querier) (int64, error) {
	return reconciler.ReplayDLQ(ctx, dbq)
}
