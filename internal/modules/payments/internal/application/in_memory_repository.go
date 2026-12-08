package application

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments/internal/domain"
)

type InMemoryRepository struct {
	mu       sync.RWMutex
	payments map[uuid.UUID]*domain.Payment
	refunds  map[uuid.UUID]*domain.Refund
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{
		payments: make(map[uuid.UUID]*domain.Payment),
		refunds:  make(map[uuid.UUID]*domain.Refund),
	}
}

func (r *InMemoryRepository) Save(_ context.Context, payment *domain.Payment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *payment
	copy.Allocations = append([]domain.PaymentAllocation(nil), payment.Allocations...)
	r.payments[payment.ID] = &copy
	return nil
}

func (r *InMemoryRepository) Get(_ context.Context, id uuid.UUID) (*domain.Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	payment, ok := r.payments[id]
	if !ok {
		return nil, domain.ErrInvalidPaymentAmount
	}
	copy := *payment
	copy.Allocations = append([]domain.PaymentAllocation(nil), payment.Allocations...)
	return &copy, nil
}

func (r *InMemoryRepository) SaveRefund(_ context.Context, refund *domain.Refund) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *refund
	r.refunds[refund.ID] = &copy
	return nil
}
