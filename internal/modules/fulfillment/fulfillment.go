package fulfillment

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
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
func (s *fulfillmentService) RecordDelivery(_ context.Context, orderID uuid.UUID, orderStatus string, delivery *Delivery, ordered, delivered map[uuid.UUID]decimal.Decimal) (*Delivery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	created, err := domain.NewDelivery(delivery.ID, delivery.TenantID, delivery.CompanyID, orderID, delivery.DeliveryNumber, orderStatus, delivery.Lines, ordered, delivered)
	if err != nil {
		return nil, err
	}
	s.store[created.ID] = created
	if s.delivered[orderID] == nil {
		s.delivered[orderID] = make(map[uuid.UUID]decimal.Decimal)
	}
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
