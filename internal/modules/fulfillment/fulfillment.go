package fulfillment

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	postgresadapter "github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/adapters/postgres"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type Delivery = domain.Delivery
type DeliveryLine = domain.DeliveryLine

var (
	ErrOrderNotConfirmed      = domain.ErrOrderNotConfirmed
	ErrOverDeliveryNotAllowed = domain.ErrOverDeliveryNotAllowed
	ErrDeliveryImmutable      = domain.ErrDeliveryImmutable
)

type FulfillmentService interface {
	RecordDelivery(ctx context.Context, orderID uuid.UUID, orderStatus string, delivery *Delivery, ordered, delivered map[uuid.UUID]decimal.Decimal) (*Delivery, error)
	GetDeliveredSummary(ctx context.Context, orderID uuid.UUID) (map[uuid.UUID]decimal.Decimal, error)
}

type fulfillmentService struct {
	mu        sync.Mutex
	store     map[uuid.UUID]*Delivery
	delivered map[uuid.UUID]map[uuid.UUID]decimal.Decimal
}

func NewFulfillmentService() FulfillmentService {
	return &fulfillmentService{store: make(map[uuid.UUID]*Delivery), delivered: make(map[uuid.UUID]map[uuid.UUID]decimal.Decimal)}
}
func NewPostgresFulfillmentService(uow db.UnitOfWork, bus eventbus.EventBus, recorder audit.AuditRecorder) FulfillmentService {
	return postgresadapter.NewService(uow, bus, recorder)
}
func (s *fulfillmentService) RecordDelivery(_ context.Context, orderID uuid.UUID, orderStatus string, delivery *Delivery, ordered, delivered map[uuid.UUID]decimal.Decimal) (*Delivery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if delivery == nil {
		return nil, ErrOverDeliveryNotAllowed
	}
	if delivery.ID == uuid.Nil {
		delivery.ID = uuid.New()
	}
	current := make(map[uuid.UUID]decimal.Decimal, len(delivered))
	for lineID, quantity := range delivered {
		current[lineID] = quantity
	}
	for lineID, quantity := range s.delivered[orderID] {
		current[lineID] = quantity
	}
	if s.delivered[orderID] == nil {
		s.delivered[orderID] = current
	}
	lines := append([]DeliveryLine(nil), delivery.Lines...)
	for i := range lines {
		if lines[i].ID == uuid.Nil {
			lines[i].ID = uuid.New()
		}
	}
	created, err := domain.NewDelivery(delivery.ID, delivery.TenantID, delivery.CompanyID, orderID, delivery.DeliveryNumber, orderStatus, lines, ordered, current)
	if err != nil {
		return nil, err
	}
	s.store[created.ID] = created
	for _, line := range created.Lines {
		s.delivered[orderID][line.OrderLineID] = s.delivered[orderID][line.OrderLineID].Add(line.Quantity)
	}
	return cloneDelivery(created), nil
}
func (s *fulfillmentService) GetDeliveredSummary(_ context.Context, orderID uuid.UUID) (map[uuid.UUID]decimal.Decimal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[uuid.UUID]decimal.Decimal)
	for id, q := range s.delivered[orderID] {
		out[id] = q
	}
	return out, nil
}
func cloneDelivery(d *Delivery) *Delivery {
	copy := *d
	copy.Lines = append([]DeliveryLine(nil), d.Lines...)
	return &copy
}
