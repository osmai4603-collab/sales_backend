package application

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/domain"
)

type InMemoryRepository struct {
	mu    sync.RWMutex
	store map[uuid.UUID]*domain.SalesOrder
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{store: make(map[uuid.UUID]*domain.SalesOrder)}
}

func (r *InMemoryRepository) Create(_ context.Context, order *domain.SalesOrder) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[order.ID] = cloneOrder(order)
	return nil
}

func (r *InMemoryRepository) Get(_ context.Context, id uuid.UUID) (*domain.SalesOrder, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	order, ok := r.store[id]
	if !ok {
		return nil, domain.ErrEmptyOrInvalidOrder
	}
	return cloneOrder(order), nil
}

func (r *InMemoryRepository) Update(ctx context.Context, order *domain.SalesOrder) error {
	return r.Create(ctx, order)
}

func cloneOrder(order *domain.SalesOrder) *domain.SalesOrder {
	copy := *order
	copy.Lines = append([]domain.OrderLine(nil), order.Lines...)
	copy.Approvals = append([]domain.OrderApproval(nil), order.Approvals...)
	return &copy
}
