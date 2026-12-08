package application

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
)

type InMemoryRepository struct {
	mu    sync.RWMutex
	store map[uuid.UUID]*domain.Delivery
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{store: make(map[uuid.UUID]*domain.Delivery)}
}

func (r *InMemoryRepository) Create(_ context.Context, delivery *domain.Delivery) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *delivery
	copy.Lines = append([]domain.DeliveryLine(nil), delivery.Lines...)
	r.store[delivery.ID] = &copy
	return nil
}

func (r *InMemoryRepository) Get(_ context.Context, id uuid.UUID) (*domain.Delivery, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	delivery, ok := r.store[id]
	if !ok {
		return nil, domain.ErrDeliveryImmutable
	}
	copy := *delivery
	copy.Lines = append([]domain.DeliveryLine(nil), delivery.Lines...)
	return &copy, nil
}
