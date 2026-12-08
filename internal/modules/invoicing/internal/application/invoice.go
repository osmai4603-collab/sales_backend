package application

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
	"github.com/shopspring/decimal"
)

type InvoiceRepository interface {
	Create(context.Context, *domain.SalesInvoice) error
	Get(context.Context, uuid.UUID) (*domain.SalesInvoice, error)
	Update(context.Context, *domain.SalesInvoice) error
}

type InvoiceUseCase struct{}

func (InvoiceUseCase) Create(invoice *domain.SalesInvoice, policy string, ordered, delivered, previously map[uuid.UUID]decimal.Decimal) (*domain.SalesInvoice, error) {
	if err := domain.CheckEligibility(policy, ordered, delivered, previously, invoice.Lines); err != nil {
		return nil, err
	}
	return domain.NewSalesInvoice(invoice.ID, invoice.TenantID, invoice.CompanyID, invoice.CustomerID, invoice.OrderID, invoice.InvoiceNumber, invoice.Currency, invoice.CreatedBy, invoice.Lines, invoice.Subtotal, invoice.DiscountTotal, invoice.TaxTotal, invoice.Total)
}
