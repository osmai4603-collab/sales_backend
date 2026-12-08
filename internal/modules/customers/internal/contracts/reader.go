package contracts

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

var ErrValidation = errors.New("customer validation failed")

type CustomerOrderSnapshot struct {
	CustomerRef              string
	DefaultCurrency          string
	Status                   string
	HasDefaultBillingAddress bool
}

type CustomerReader interface {
	GetCustomerRef(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID) (string, error)
	GetActiveCustomerForOrder(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID) (CustomerOrderSnapshot, error)
	GetCustomerPaymentSnapshot(ctx context.Context, tx db.Tx, tenantID, companyID, customerID uuid.UUID) (CustomerOrderSnapshot, error)
}
