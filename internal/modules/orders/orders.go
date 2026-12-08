package orders

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	postgresadapter "github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/adapters/postgres"
	orderapplication "github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type OrderStatus = domain.OrderStatus
type FulfillmentStatus = domain.FulfillmentStatus
type InvoicingStatus = domain.InvoicingStatus
type PaymentStatus = domain.PaymentStatus
type InvoicingPolicy = domain.InvoicingPolicy
type SalesOrder = domain.SalesOrder
type OrderLine = domain.OrderLine
type OrderApproval = domain.OrderApproval

const (
	Draft                = domain.Draft
	Pending              = domain.Pending
	Confirmed            = domain.Confirmed
	Closed               = domain.Closed
	Cancelled            = domain.Cancelled
	NotStarted           = domain.NotStarted
	PartialFulfillment   = domain.PartialFulfillment
	FulfillmentCompleted = domain.FulfillmentCompleted
	NotInvoiced          = domain.NotInvoiced
	PartialInvoicing     = domain.PartialInvoicing
	FullyInvoiced        = domain.FullyInvoiced
	Unpaid               = domain.Unpaid
	PartialPayment       = domain.PartialPayment
	Paid                 = domain.Paid
	Ordered              = domain.Ordered
	Delivered            = domain.Delivered
)

var (
	ErrEmptyOrInvalidOrder     = domain.ErrEmptyOrInvalidOrder
	ErrSegregationOfDuties     = domain.ErrSegregationOfDuties
	ErrInvalidApproval         = domain.ErrInvalidApproval
	ErrOrderAlreadyInExecution = domain.ErrOrderAlreadyInExecution
	ErrInvalidOrderTransition  = domain.ErrInvalidOrderTransition
	ErrOrderNotConfirmed       = domain.ErrOrderNotConfirmed
	ErrOrderCannotBeClosed     = domain.ErrOrderCannotBeClosed
	ErrCreditBlocked           = domain.ErrCreditBlocked
)

type OrderService interface {
	CreateOrder(ctx context.Context, order *SalesOrder) (*SalesOrder, error)
	ConfirmOrder(ctx context.Context, id uuid.UUID) (*SalesOrder, error)
	ApproveOrder(ctx context.Context, id uuid.UUID, approvalType string, requester, approver uuid.UUID) (*SalesOrder, error)
	CancelOrder(ctx context.Context, id uuid.UUID) (*SalesOrder, error)
	GetOrderSnapshot(ctx context.Context, id uuid.UUID) (*SalesOrder, error)
	UpdateFulfillmentStatus(ctx context.Context, id uuid.UUID, status FulfillmentStatus) (*SalesOrder, error)
	UpdateInvoicingStatus(ctx context.Context, id uuid.UUID, status InvoicingStatus) (*SalesOrder, error)
	UpdatePaymentStatus(ctx context.Context, id uuid.UUID, status PaymentStatus) (*SalesOrder, error)
}

type OrderReader interface {
	GetOrderSnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, orderID uuid.UUID) (*SalesOrder, error)
	AddDeliveredQuantitiesTx(ctx context.Context, tx db.Tx, tenantID, companyID, orderID uuid.UUID, quantities map[uuid.UUID]decimal.Decimal) error
}

func NewPostgresOrderReader(readers ...any) OrderReader {
	return postgresadapter.NewOrderReader(readers...)
}

type orderService struct {
	mu    sync.RWMutex
	store map[uuid.UUID]*SalesOrder
	repo  orderapplication.OrderRepository
}

func NewOrderService() OrderService { return &orderService{store: make(map[uuid.UUID]*SalesOrder)} }
func NewOrderServiceWithRepository(repo orderapplication.OrderRepository) OrderService {
	return &orderService{store: make(map[uuid.UUID]*SalesOrder), repo: repo}
}

func NewPostgresOrderService(uow db.UnitOfWork, bus eventbus.EventBus, recorder audit.AuditRecorder, readers ...any) OrderService {
	return postgresadapter.NewService(uow, bus, recorder, readers...)
}

func (s *orderService) CreateOrder(_ context.Context, order *SalesOrder) (*SalesOrder, error) {
	if order == nil {
		return nil, ErrEmptyOrInvalidOrder
	}
	created, err := (&orderapplication.CreateInput{
		Order:              order,
		MaximumDiscountPct: decimal.NewFromInt(100),
		RequestedBy:        uuid.Nil,
	}).Prepare()
	if err != nil {
		return nil, err
	}
	created.Approvals = append([]OrderApproval(nil), order.Approvals...)
	if len(created.Approvals) > 0 {
		created.OrderStatus = Pending
	}
	s.mu.Lock()
	s.store[created.ID] = created
	s.mu.Unlock()
	if s.repo != nil {
		if err := s.repo.Create(context.Background(), created); err != nil {
			return nil, err
		}
	}
	return cloneOrder(created), nil
}

func (s *orderService) ConfirmOrder(_ context.Context, id uuid.UUID) (*SalesOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidOrderTransition
	}
	if err := o.Confirm(); err != nil {
		return nil, err
	}
	return cloneOrder(o), nil
}
func (s *orderService) ApproveOrder(_ context.Context, id uuid.UUID, typ string, requester, approver uuid.UUID) (*SalesOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidOrderTransition
	}
	if err := o.Approve(typ, requester, approver); err != nil {
		return nil, err
	}
	return cloneOrder(o), nil
}
func (s *orderService) CancelOrder(_ context.Context, id uuid.UUID) (*SalesOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidOrderTransition
	}
	if err := o.Cancel(); err != nil {
		return nil, err
	}
	return cloneOrder(o), nil
}
func (s *orderService) GetOrderSnapshot(_ context.Context, id uuid.UUID) (*SalesOrder, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	o, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidOrderTransition
	}
	return cloneOrder(o), nil
}
func (s *orderService) UpdateFulfillmentStatus(_ context.Context, id uuid.UUID, status FulfillmentStatus) (*SalesOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidOrderTransition
	}
	o.FulfillmentStatus = status
	o.Version++
	return cloneOrder(o), nil
}
func (s *orderService) UpdateInvoicingStatus(_ context.Context, id uuid.UUID, status InvoicingStatus) (*SalesOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidOrderTransition
	}
	o.InvoicingStatus = status
	o.Version++
	return cloneOrder(o), nil
}
func (s *orderService) UpdatePaymentStatus(_ context.Context, id uuid.UUID, status PaymentStatus) (*SalesOrder, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidOrderTransition
	}
	o.PaymentStatus = status
	o.Version++
	return cloneOrder(o), nil
}
func cloneOrder(o *SalesOrder) *SalesOrder {
	copy := *o
	copy.Lines = append([]OrderLine(nil), o.Lines...)
	copy.Approvals = append([]OrderApproval(nil), o.Approvals...)
	return &copy
}
