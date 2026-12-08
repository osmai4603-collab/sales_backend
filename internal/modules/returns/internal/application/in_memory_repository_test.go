package application

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns/internal/domain"
)

func TestInMemoryRepositoryCreatesAndGetsReturn(t *testing.T) {
	repo := NewInMemoryRepository()
	ret := &domain.SalesReturn{ID: uuid.New()}
	if err := repo.Create(context.Background(), ret); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(context.Background(), ret.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != ret.ID {
		t.Fatalf("return id = %v, want %v", got.ID, ret.ID)
	}
}
