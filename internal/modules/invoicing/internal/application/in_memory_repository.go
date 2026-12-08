package application

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
)

type InMemoryRepository struct {
	mu       sync.RWMutex
	invoices map[uuid.UUID]*domain.SalesInvoice
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{invoices: make(map[uuid.UUID]*domain.SalesInvoice)}
}

func (r *InMemoryRepository) Create(_ context.Context, invoice *domain.SalesInvoice) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *invoice
	copy.Lines = append([]domain.InvoiceLine(nil), invoice.Lines...)
	r.invoices[invoice.ID] = &copy
	return nil
}

func (r *InMemoryRepository) Get(_ context.Context, id uuid.UUID) (*domain.SalesInvoice, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	invoice, ok := r.invoices[id]
	if !ok {
		return nil, domain.ErrMissingOriginalInvoice
	}
	copy := *invoice
	copy.Lines = append([]domain.InvoiceLine(nil), invoice.Lines...)
	return &copy, nil
}

func (r *InMemoryRepository) Update(ctx context.Context, invoice *domain.SalesInvoice) error {
	return r.Create(ctx, invoice)
}
