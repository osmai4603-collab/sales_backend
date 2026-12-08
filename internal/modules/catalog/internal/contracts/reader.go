package contracts

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type ProductSnapshot struct {
	ID         uuid.UUID
	ItemRef    string
	Name       string
	BaseUOMID  uuid.UUID
	UOMCode    string
	TaxCode    string
	IsSellable bool
}

type CatalogReader interface {
	ResolveProductUnits(ctx context.Context, tx db.Tx, tenantID, companyID uuid.UUID, productIDs []uuid.UUID) (map[uuid.UUID]ProductSnapshot, error)
}
