package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments/internal/domain"
)

type PaymentRepository interface {
	Save(context.Context, *domain.Payment) error
	Get(context.Context, uuid.UUID) (*domain.Payment, error)
	SaveRefund(context.Context, *domain.Refund) error
}

type PaymentUseCase struct{}

func (PaymentUseCase) Create(payment *domain.Payment) (*domain.Payment, error) {
	return domain.NewPayment(payment.ID, payment.TenantID, payment.CompanyID, payment.CustomerID, payment.PaymentType, payment.Amount, payment.Currency, payment.IdempotencyKey)
}
