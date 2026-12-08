package contracts

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/shopspring/decimal"
)

type InvoiceSnapshot struct {
	ID               uuid.UUID
	CustomerID       uuid.UUID
	CompanyID        uuid.UUID
	OrderID          uuid.UUID
	InvoiceNumber    string
	CustomerRef      string
	Currency         string
	Total            decimal.Decimal
	CommercialStatus string
	Lines            []domain.InvoiceLine
}

type CreditNoteSnapshot struct {
	ID               uuid.UUID
	CustomerID       uuid.UUID
	Total            decimal.Decimal
	CommercialStatus string
}

type InvoiceReader interface {
	GetInvoiceSnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, invoiceID uuid.UUID) (*InvoiceSnapshot, error)
	GetCreditNoteSnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, creditNoteID uuid.UUID) (*CreditNoteSnapshot, error)
}
