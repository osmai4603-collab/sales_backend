package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns/internal/domain"
	"github.com/shopspring/decimal"
)

type ReturnRepository interface {
	Create(context.Context, *domain.SalesReturn) error
	Get(context.Context, uuid.UUID) (*domain.SalesReturn, error)
	Update(context.Context, *domain.SalesReturn) error
}

type ReturnUseCase struct{}

func (ReturnUseCase) Create(ret *domain.SalesReturn, returnable, previous map[uuid.UUID]decimal.Decimal) (*domain.SalesReturn, error) {
	return domain.NewSalesReturn(ret.ID, ret.TenantID, ret.CompanyID, ret.OriginalInvoiceID, ret.DeliveryID, ret.ReturnNumber, ret.Reason, ret.Lines, returnable, previous)
}
