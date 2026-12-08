package application

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
)

func TestInMemoryRepositoryCreatesAndGetsDelivery(t *testing.T) {
	repo := NewInMemoryRepository()
	delivery := &domain.Delivery{ID: uuid.New()}
	if err := repo.Create(context.Background(), delivery); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(context.Background(), delivery.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != delivery.ID {
		t.Fatalf("delivery id = %v, want %v", got.ID, delivery.ID)
	}
}
