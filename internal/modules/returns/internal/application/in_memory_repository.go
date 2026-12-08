package application

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns/internal/domain"
)

type InMemoryRepository struct {
	mu    sync.RWMutex
	store map[uuid.UUID]*domain.SalesReturn
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{store: make(map[uuid.UUID]*domain.SalesReturn)}
}

func (r *InMemoryRepository) Create(_ context.Context, ret *domain.SalesReturn) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *ret
	copy.Lines = append([]domain.ReturnLine(nil), ret.Lines...)
	r.store[ret.ID] = &copy
	return nil
}

func (r *InMemoryRepository) Get(_ context.Context, id uuid.UUID) (*domain.SalesReturn, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ret, ok := r.store[id]
	if !ok {
		return nil, domain.ErrMissingReturnReference
	}
	copy := *ret
	copy.Lines = append([]domain.ReturnLine(nil), ret.Lines...)
	return &copy, nil
}

func (r *InMemoryRepository) Update(ctx context.Context, ret *domain.SalesReturn) error {
	return r.Create(ctx, ret)
}
