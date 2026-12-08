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
	ErrInvalidNoteLines         = errors.New("credit and debit notes require valid invoice lines")
	ErrSegregationOfDuties      = errors.New("invoice creator cannot approve the invoice")
)

type InvoiceLine struct {
	ID          uuid.UUID       `json:"id"`
	OrderLineID uuid.UUID       `json:"order_line_id"`
	ProductID   uuid.UUID       `json:"product_id"`
	Quantity    decimal.Decimal `json:"quantity"`
	UnitPrice   decimal.Decimal `json:"unit_price"`
	Discount    decimal.Decimal `json:"discount"`
	Tax         decimal.Decimal `json:"tax"`
	NetAmount   decimal.Decimal `json:"net_amount"`
}

type SalesInvoice struct {
	ID               uuid.UUID       `json:"id"`
	TenantID         uuid.UUID       `json:"tenant_id"`
	CompanyID        uuid.UUID       `json:"company_id"`
	CustomerID       uuid.UUID       `json:"customer_id"`
	OrderID          uuid.UUID       `json:"order_id"`
	InvoiceNumber    string          `json:"invoice_number"`
	Currency         string          `json:"currency"`
	CommercialStatus string          `json:"commercial_status"`
	AccountingStatus string          `json:"accounting_status"`
	Subtotal         decimal.Decimal `json:"subtotal"`
	DiscountTotal    decimal.Decimal `json:"discount_total"`
	TaxTotal         decimal.Decimal `json:"tax_total"`
	Total            decimal.Decimal `json:"total"`
	Lines            []InvoiceLine   `json:"lines"`
	CreatedBy        uuid.UUID       `json:"created_by"`
	PostedBy         uuid.UUID       `json:"posted_by"`
	PostedSnapshot   []byte          `json:"posted_snapshot"`
}

type CreditNote struct {
	ID                uuid.UUID               `json:"id"`
	TenantID          uuid.UUID               `json:"tenant_id"`
	CompanyID         uuid.UUID               `json:"company_id"`
	CustomerID        uuid.UUID               `json:"customer_id"`
	OriginalInvoiceID uuid.UUID               `json:"original_invoice_id"`
	CreditNoteNumber  string                  `json:"credit_note_number"`
	Currency          string                  `json:"currency"`
	CommercialStatus  string                  `json:"commercial_status"`
	Total             decimal.Decimal         `json:"total"`
	Lines             []InvoiceAdjustmentLine `json:"lines"`
}

type DebitNote struct {
	ID                uuid.UUID               `json:"id"`
	TenantID          uuid.UUID               `json:"tenant_id"`
	CompanyID         uuid.UUID               `json:"company_id"`
	CustomerID        uuid.UUID               `json:"customer_id"`
	OriginalInvoiceID uuid.UUID               `json:"original_invoice_id"`
	DebitNoteNumber   string                  `json:"debit_note_number"`
	Currency          string                  `json:"currency"`
	CommercialStatus  string                  `json:"commercial_status"`
	Total             decimal.Decimal         `json:"total"`
	Lines             []InvoiceAdjustmentLine `json:"lines"`
}

type InvoiceAdjustmentLine struct {
	InvoiceLineID uuid.UUID       `json:"invoice_line_id"`
	Quantity      decimal.Decimal `json:"quantity"`
}

func ValidateInvoiceAdjustmentLines(lines []InvoiceAdjustmentLine) error {
	if len(lines) == 0 {
		return ErrInvalidNoteLines
	}
	for _, line := range lines {
		if line.InvoiceLineID == uuid.Nil || line.Quantity.LessThanOrEqual(decimal.Zero) {
			return ErrInvalidNoteLines
		}
	}
	return nil
}

func InvoiceAdjustmentTotals(invoice *SalesInvoice, lines []InvoiceAdjustmentLine, credit bool) (
	subtotal, discount, tax, total decimal.Decimal, err error,
) {
	if invoice == nil {
		return decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, ErrMissingOriginalInvoice
	}
	if err := ValidateInvoiceAdjustmentLines(lines); err != nil {
		return decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, err
	}
	invoiceLines := make(map[uuid.UUID]InvoiceLine, len(invoice.Lines))
	for _, line := range invoice.Lines {
		invoiceLines[line.ID] = line
	}
	requested := make(map[uuid.UUID]decimal.Decimal, len(lines))
	for _, line := range lines {
		requested[line.InvoiceLineID] = requested[line.InvoiceLineID].Add(line.Quantity)
	}
	for lineID, quantity := range requested {
		line, ok := invoiceLines[lineID]
		if !ok || line.Quantity.LessThanOrEqual(decimal.Zero) {
			return decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, ErrInvalidNoteLines
		}
		if credit && quantity.GreaterThan(line.Quantity) {
			return decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero, ErrCreditExceedsInvoice
		}
		base := quantity.Mul(line.UnitPrice).Round(4)
		lineDiscount := line.Discount.Div(line.Quantity).Mul(quantity).Round(4)
		lineTax := line.Tax.Div(line.Quantity).Mul(quantity).Round(4)
		subtotal = subtotal.Add(base)
		discount = discount.Add(lineDiscount)
		tax = tax.Add(lineTax)
	}
	total = subtotal.Sub(discount).Add(tax).Round(4)
	return subtotal, discount, tax, total, nil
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
	requested := make(map[uuid.UUID]decimal.Decimal, len(lines))
	for _, line := range lines {
		if line.OrderLineID == uuid.Nil || line.Quantity.LessThanOrEqual(decimal.Zero) {
			return ErrInvalidInvoiceLines
		}
		requested[line.OrderLineID] = requested[line.OrderLineID].Add(line.Quantity)
	}
	for orderLineID, quantity := range requested {
		eligible := ordered[orderLineID].Sub(previouslyInvoiced[orderLineID])
		if policy == "DELIVERED" {
			eligible = delivered[orderLineID].Sub(previouslyInvoiced[orderLineID])
		}
		if eligible.LessThan(quantity) {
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
