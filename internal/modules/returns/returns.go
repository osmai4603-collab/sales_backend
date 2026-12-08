package returns

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns/internal/domain"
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
	RequestReturn(ctx context.Context, ret *SalesReturn, returnable, previous map[uuid.UUID]decimal.Decimal) (*SalesReturn, error)
	ApproveReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error)
	InspectAndCompleteReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error)
	GetReturnSummary(ctx context.Context, id uuid.UUID) (*SalesReturn, error)
}

type returnsService struct {
	mu    sync.Mutex
	store map[uuid.UUID]*SalesReturn
}

func NewReturnsService() ReturnsService {
	return &returnsService{store: make(map[uuid.UUID]*SalesReturn)}
}
func (s *returnsService) RequestReturn(_ context.Context, ret *SalesReturn, returnable, previous map[uuid.UUID]decimal.Decimal) (*SalesReturn, error) {
	created, err := domain.NewSalesReturn(ret.ID, ret.TenantID, ret.CompanyID, ret.OriginalInvoiceID, ret.DeliveryID, ret.ReturnNumber, ret.Reason, ret.Lines, returnable, previous)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.store[created.ID] = created
	s.mu.Unlock()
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
func (s *returnsService) InspectAndCompleteReturn(_ context.Context, id uuid.UUID) (*SalesReturn, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidReturnTransition
	}
	if err := r.Inspect(); err != nil {
		return nil, err
	}
	if err := r.Complete(); err != nil {
		return nil, err
	}
	return cloneReturn(r), nil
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
