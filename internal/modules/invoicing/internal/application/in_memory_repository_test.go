package application

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
)

func TestInMemoryRepositoryCreatesAndGetsInvoice(t *testing.T) {
	repo := NewInMemoryRepository()
	invoice := &domain.SalesInvoice{ID: uuid.New()}
	if err := repo.Create(context.Background(), invoice); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(context.Background(), invoice.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != invoice.ID {
		t.Fatalf("invoice id = %v, want %v", got.ID, invoice.ID)
	}
}
