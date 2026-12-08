package application

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments/internal/domain"
)

func TestInMemoryRepositoryCreatesAndGetsPayment(t *testing.T) {
	repo := NewInMemoryRepository()
	payment := &domain.Payment{ID: uuid.New()}
	if err := repo.Save(context.Background(), payment); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(context.Background(), payment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != payment.ID {
		t.Fatalf("payment id = %v, want %v", got.ID, payment.ID)
	}
}
