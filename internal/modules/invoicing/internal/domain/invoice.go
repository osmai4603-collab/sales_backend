package domain

import (
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrInvalidInvoiceLines      = errors.New("invoice must have at least one positive line")
	ErrExceedsDeliveredQuantity = errors.New("invoice quantity exceeds delivered quantity")
	ErrExceedsOrderedQuantity   = errors.New("invoice quantity exceeds ordered quantity")
	ErrInvalidInvoiceTotals     = errors.New("invoice totals do not balance")
	ErrInvoiceImmutable         = errors.New("posted invoice is immutable")
	ErrMissingOriginalInvoice   = errors.New("credit note requires a valid original invoice")
	ErrCreditExceedsInvoice     = errors.New("credit notes exceed original invoice")
	ErrSegregationOfDuties      = errors.New("invoice creator cannot approve the invoice")
)

type InvoiceLine struct {
	ID          uuid.UUID
	OrderLineID uuid.UUID
	ProductID   uuid.UUID
	Quantity    decimal.Decimal
	UnitPrice   decimal.Decimal
	Discount    decimal.Decimal
	Tax         decimal.Decimal
	NetAmount   decimal.Decimal
}

type SalesInvoice struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	CompanyID        uuid.UUID
	CustomerID       uuid.UUID
	OrderID          uuid.UUID
	InvoiceNumber    string
	Currency         string
	CommercialStatus string
	AccountingStatus string
	Subtotal         decimal.Decimal
	DiscountTotal    decimal.Decimal
	TaxTotal         decimal.Decimal
	Total            decimal.Decimal
	Lines            []InvoiceLine
	CreatedBy        uuid.UUID
	PostedBy         uuid.UUID
	PostedSnapshot   []byte
}

type CreditNote struct {
	ID                uuid.UUID
	TenantID          uuid.UUID
	CompanyID         uuid.UUID
	CustomerID        uuid.UUID
	OriginalInvoiceID uuid.UUID
	CreditNoteNumber  string
	Currency          string
	CommercialStatus  string
	Total             decimal.Decimal
}

type DebitNote struct {
	ID                uuid.UUID
	TenantID          uuid.UUID
	CompanyID         uuid.UUID
	CustomerID        uuid.UUID
	OriginalInvoiceID uuid.UUID
	DebitNoteNumber   string
	Currency          string
	CommercialStatus  string
	Total             decimal.Decimal
}

func NewSalesInvoice(id, tenant, company, customer, order uuid.UUID, number, currency string, createdBy uuid.UUID, lines []InvoiceLine, subtotal, discount, tax, total decimal.Decimal) (*SalesInvoice, error) {
	if len(lines) == 0 {
		return nil, ErrInvalidInvoiceLines
	}
	for _, l := range lines {
		if l.Quantity.LessThanOrEqual(decimal.Zero) || l.UnitPrice.LessThan(decimal.Zero) || l.NetAmount.LessThan(decimal.Zero) {
			return nil, ErrInvalidInvoiceLines
		}
	}
	expected := subtotal.Sub(discount).Add(tax)
	if !expected.Equal(total) {
		return nil, ErrInvalidInvoiceTotals
	}
	return &SalesInvoice{ID: id, TenantID: tenant, CompanyID: company, CustomerID: customer, OrderID: order, InvoiceNumber: number, Currency: currency, CommercialStatus: "DRAFT", AccountingStatus: "PENDING", Subtotal: subtotal, DiscountTotal: discount, TaxTotal: tax, Total: total, Lines: append([]InvoiceLine(nil), lines...), CreatedBy: createdBy}, nil
}

func CheckEligibility(policy string, ordered, delivered, previouslyInvoiced map[uuid.UUID]decimal.Decimal, lines []InvoiceLine) error {
	for _, line := range lines {
		if line.Quantity.LessThanOrEqual(decimal.Zero) {
			return ErrInvalidInvoiceLines
		}
		eligible := ordered[line.OrderLineID].Sub(previouslyInvoiced[line.OrderLineID])
		if policy == "DELIVERED" {
			eligible = delivered[line.OrderLineID].Sub(previouslyInvoiced[line.OrderLineID])
		}
		if eligible.LessThan(line.Quantity) {
			if policy == "DELIVERED" {
				return ErrExceedsDeliveredQuantity
			}
			return ErrExceedsOrderedQuantity
		}
	}
	return nil
}

func (i *SalesInvoice) ApproveAndPost(approver uuid.UUID) error {
	if i.CommercialStatus == "COMMERCIAL_POSTED" {
		return ErrInvoiceImmutable
	}
	if i.CreatedBy != uuid.Nil && i.CreatedBy == approver {
		return ErrSegregationOfDuties
	}
	i.CommercialStatus = "COMMERCIAL_POSTED"
	i.PostedBy = approver
	i.PostedSnapshot = []byte(i.InvoiceNumber)
	return nil
}
