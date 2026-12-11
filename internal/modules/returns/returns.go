package returns

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	postgresadapter "github.com/osmai4603-collab/sales_backend/internal/modules/returns/internal/adapters/postgres"
	returnapplication "github.com/osmai4603-collab/sales_backend/internal/modules/returns/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type SalesReturn = domain.SalesReturn
type ReturnLine = domain.ReturnLine

var (
	ErrMissingReturnReference    = domain.ErrMissingReturnReference
	ErrExceedsReturnableQuantity = domain.ErrExceedsReturnableQuantity
	ErrInvalidReturnTransition   = domain.ErrInvalidReturnTransition
)

type ReturnsService interface {
	RequestReturn(ctx context.Context, ret *SalesReturn, quantitySnapshots ...map[uuid.UUID]decimal.Decimal) (*SalesReturn, error)
	ApproveReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error)
	InspectReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error)
	CompleteReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error)
	RejectReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error)
	GetReturnSummary(ctx context.Context, id uuid.UUID) (*SalesReturn, error)
	ListReturns(ctx context.Context, status string, page, pageSize int) ([]*SalesReturn, int, error)
}

type returnsService struct {
	mu    sync.Mutex
	store map[uuid.UUID]*SalesReturn
	repo  returnapplication.ReturnRepository
}

func NewReturnsService() ReturnsService {
	return &returnsService{store: make(map[uuid.UUID]*SalesReturn)}
}
func NewReturnsServiceWithRepository(repo returnapplication.ReturnRepository) ReturnsService {
	return &returnsService{store: make(map[uuid.UUID]*SalesReturn), repo: repo}
}

func NewPostgresReturnsService(
	uow db.UnitOfWork,
	bus eventbus.EventBus,
	recorder audit.AuditRecorder,
	invoiceReader invoicing.InvoiceReader,
	deliveryReader fulfillment.DeliveryReader,
	orderReader orders.OrderReader,
) ReturnsService {
	return postgresadapter.NewService(uow, bus, recorder, invoiceReader, deliveryReader, orderReader)
}
func (s *returnsService) RequestReturn(_ context.Context, ret *SalesReturn, quantitySnapshots ...map[uuid.UUID]decimal.Decimal) (*SalesReturn, error) {
	returnable, previous := make(map[uuid.UUID]decimal.Decimal), make(map[uuid.UUID]decimal.Decimal)
	if len(quantitySnapshots) > 0 {
		returnable = quantitySnapshots[0]
	}
	if len(quantitySnapshots) > 1 {
		previous = quantitySnapshots[1]
	}
	created, err := (returnapplication.ReturnUseCase{}).Create(ret, returnable, previous)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.store[created.ID] = created
	s.mu.Unlock()
	if s.repo != nil {
		if err := s.repo.Create(context.Background(), created); err != nil {
			return nil, err
		}
	}
	return cloneReturn(created), nil
}
func (s *returnsService) ApproveReturn(_ context.Context, id uuid.UUID) (*SalesReturn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidReturnTransition
	}
	if err := r.Approve(); err != nil {
		return nil, err
	}
	return cloneReturn(r), nil
}
func (s *returnsService) InspectReturn(_ context.Context, id uuid.UUID) (*SalesReturn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidReturnTransition
	}
	if err := r.Inspect(); err != nil {
		return nil, err
	}
	return cloneReturn(r), nil
}
func (s *returnsService) CompleteReturn(_ context.Context, id uuid.UUID) (*SalesReturn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidReturnTransition
	}
	if err := r.Complete(); err != nil {
		return nil, err
	}
	return cloneReturn(r), nil
}
func (s *returnsService) RejectReturn(_ context.Context, id uuid.UUID) (*SalesReturn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidReturnTransition
	}
	if err := r.Reject(); err != nil {
		return nil, err
	}
	return cloneReturn(r), nil
}
func (s *returnsService) ListReturns(_ context.Context, status string, page, pageSize int) ([]*SalesReturn, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]*SalesReturn, 0)
	for _, r := range s.store {
		if status != "" && r.Status != status {
			continue
		}
		copy := *r
		items = append(items, &copy)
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
func (s *returnsService) GetReturnSummary(_ context.Context, id uuid.UUID) (*SalesReturn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidReturnTransition
	}
	return cloneReturn(r), nil
}
func cloneReturn(r *SalesReturn) *SalesReturn {
	copy := *r
	copy.Lines = append([]ReturnLine(nil), r.Lines...)
	return &copy
}
