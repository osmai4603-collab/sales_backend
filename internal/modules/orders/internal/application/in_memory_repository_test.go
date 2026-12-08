package application

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders/internal/domain"
)

func TestInMemoryRepositoryCreatesAndGetsOrder(t *testing.T) {
	repo := NewInMemoryRepository()
	order := &domain.SalesOrder{ID: uuid.New()}
	if err := repo.Create(context.Background(), order); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(context.Background(), order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != order.ID {
		t.Fatalf("order id = %v, want %v", got.ID, order.ID)
	}
}
