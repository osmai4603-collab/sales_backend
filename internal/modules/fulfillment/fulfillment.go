package fulfillment

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	postgresadapter "github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/adapters/postgres"
	fulfillmentapplication "github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/application"
	fulfillmentcontracts "github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type Delivery = domain.Delivery
type DeliveryLine = domain.DeliveryLine

type RecordDeliveryCommand = fulfillmentapplication.RecordDeliveryCommand

var (
	ErrOrderNotConfirmed      = domain.ErrOrderNotConfirmed
	ErrOverDeliveryNotAllowed = domain.ErrOverDeliveryNotAllowed
	ErrDeliveryImmutable      = domain.ErrDeliveryImmutable
)

type FulfillmentService interface {
	RecordDelivery(ctx context.Context, cmd RecordDeliveryCommand) (*Delivery, error)
	GetDeliveredSummary(ctx context.Context, orderID uuid.UUID) (map[uuid.UUID]decimal.Decimal, error)
	ListDeliveries(ctx context.Context, orderID uuid.UUID, page, pageSize int) ([]*Delivery, int, error)
	GetDelivery(ctx context.Context, id uuid.UUID) (*Delivery, error)
}

type DeliverySnapshot = fulfillmentcontracts.DeliverySnapshot
type DeliveryReader = fulfillmentcontracts.DeliveryReader

func NewPostgresDeliveryReader(_ db.UnitOfWork) DeliveryReader {
	return postgresadapter.NewDeliveryReader()
}

type fulfillmentService struct {
	mu        sync.Mutex
	store     map[uuid.UUID]*Delivery
	delivered map[uuid.UUID]map[uuid.UUID]decimal.Decimal
	repo      fulfillmentapplication.DeliveryRepository
}

func NewFulfillmentService() FulfillmentService {
	return &fulfillmentService{store: make(map[uuid.UUID]*Delivery), delivered: make(map[uuid.UUID]map[uuid.UUID]decimal.Decimal)}
}
func NewFulfillmentServiceWithRepository(repo fulfillmentapplication.DeliveryRepository) FulfillmentService {
	return &fulfillmentService{store: make(map[uuid.UUID]*Delivery), delivered: make(map[uuid.UUID]map[uuid.UUID]decimal.Decimal), repo: repo}
}

func NewPostgresFulfillmentService(
	uow db.UnitOfWork,
	bus eventbus.EventBus,
	recorder audit.AuditRecorder,
	orderReader orders.OrderReader,
) FulfillmentService {
	return postgresadapter.NewService(uow, bus, recorder, orderReader)
}
func (s *fulfillmentService) RecordDelivery(_ context.Context, cmd RecordDeliveryCommand) (*Delivery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	orderID, orderStatus, delivery := cmd.OrderID, cmd.OrderStatus, cmd.Delivery
	ordered, delivered := cmd.Ordered, cmd.Delivered
	if ordered == nil {
		ordered = make(map[uuid.UUID]decimal.Decimal)
	}
	if delivered == nil {
		delivered = make(map[uuid.UUID]decimal.Decimal)
	}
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
	created, err := (fulfillmentapplication.DeliveryUseCase{}).Create(&domain.Delivery{
		ID: delivery.ID, TenantID: delivery.TenantID, CompanyID: delivery.CompanyID,
		OrderID: orderID, DeliveryNumber: delivery.DeliveryNumber, Lines: lines,
	}, orderStatus, ordered, current)
	if err != nil {
		return nil, err
	}
	s.store[created.ID] = created
	for _, line := range created.Lines {
		s.delivered[orderID][line.OrderLineID] = s.delivered[orderID][line.OrderLineID].Add(line.Quantity)
	}
	if s.repo != nil {
		if err := s.repo.Create(context.Background(), created); err != nil {
			return nil, err
		}
	}
	return cloneDelivery(created), nil
}
func (s *fulfillmentService) ListDeliveries(ctx context.Context, orderID uuid.UUID, page, pageSize int) ([]*Delivery, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]*Delivery, 0)
	for _, d := range s.store {
		if orderID != uuid.Nil && d.OrderID != orderID {
			continue
		}
		copy := cloneDelivery(d)
		items = append(items, copy)
	}
	total := len(items)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start >= total {
		return items[:0], total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}
func (s *fulfillmentService) GetDelivery(_ context.Context, id uuid.UUID) (*Delivery, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.store[id]
	if !ok {
		return nil, ErrOverDeliveryNotAllowed
	}
	return cloneDelivery(d), nil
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
