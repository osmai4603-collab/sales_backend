package contracts

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type DeliverySnapshot struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	CompanyID uuid.UUID
	OrderID   uuid.UUID
	Lines     []domain.DeliveryLine
}

type DeliveryReader interface {
	GetDeliverySnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, deliveryID uuid.UUID) (*DeliverySnapshot, error)
}
