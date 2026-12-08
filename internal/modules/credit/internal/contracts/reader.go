package contracts

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/credit/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type CustomerCreditState struct {
	CreditLimit decimal.Decimal
	GraceDays   int
	HasLimit    bool
	Snapshot    *domain.ExposureSnapshot
	Pending     decimal.Decimal
}

type CreditReader interface {
	GetCustomerCreditState(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID, customerRef, currency string) (CustomerCreditState, error)
}
