package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
	"github.com/shopspring/decimal"
)

type DeliveryRepository interface {
	Create(context.Context, *domain.Delivery) error
	Get(context.Context, uuid.UUID) (*domain.Delivery, error)
}

type DeliveryUseCase struct{}

func (DeliveryUseCase) Create(delivery *domain.Delivery, orderStatus string, ordered, current map[uuid.UUID]decimal.Decimal) (*domain.Delivery, error) {
	return domain.NewDelivery(delivery.ID, delivery.TenantID, delivery.CompanyID, delivery.OrderID, delivery.DeliveryNumber, orderStatus, delivery.Lines, ordered, current)
}
