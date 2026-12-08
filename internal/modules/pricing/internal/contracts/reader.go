package contracts

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type LinePriceSnapshot struct {
	TaxCode   string
	UnitPrice decimal.Decimal
	TaxRate   decimal.Decimal
}

type PricingReader interface {
	ResolveLinePrice(ctx context.Context, tx db.Tx, tenantID, companyID, customerID, productID uuid.UUID, uomID uuid.UUID, currency string) (LinePriceSnapshot, error)
	GetMaximumRoleDiscount(ctx context.Context, tx db.Tx, tenantID, companyID uuid.UUID, roles []string) (decimal.Decimal, error)
}
