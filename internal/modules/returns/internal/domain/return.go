package domain

import (
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrMissingReturnReference    = errors.New("return requires an invoice or delivery reference")
	ErrExceedsReturnableQuantity = errors.New("return quantity exceeds returnable quantity")
	ErrInvalidReturnTransition   = errors.New("invalid return state transition")
)

type ReturnLine struct {
	ID            uuid.UUID       `json:"id"`
	InvoiceLineID uuid.UUID       `json:"invoice_line_id"`
	OrderLineID   uuid.UUID       `json:"order_line_id"`
	Quantity      decimal.Decimal `json:"quantity"`
	UnitPrice     decimal.Decimal `json:"unit_price"`
	Discount      decimal.Decimal `json:"discount"`
	TaxRate       decimal.Decimal `json:"tax_rate"`
	NetAmount     decimal.Decimal `json:"net_amount"`
}

type SalesReturn struct {
	ID                uuid.UUID    `json:"id"`
	TenantID          uuid.UUID    `json:"tenant_id"`
	CompanyID         uuid.UUID    `json:"company_id"`
	OriginalInvoiceID uuid.UUID    `json:"original_invoice_id"`
	DeliveryID        uuid.UUID    `json:"delivery_id"`
	ReturnNumber      string       `json:"return_number"`
	Status            string       `json:"status"`
	Reason            string       `json:"reason"`
	Lines             []ReturnLine `json:"lines"`
}

func NewSalesReturn(id, tenant, company, invoice, delivery uuid.UUID, number, reason string, lines []ReturnLine, returnable map[uuid.UUID]decimal.Decimal, previouslyReturned map[uuid.UUID]decimal.Decimal) (*SalesReturn, error) {
	if invoice == uuid.Nil && delivery == uuid.Nil {
		return nil, ErrMissingReturnReference
	}
	if reason == "" || len(lines) == 0 {
		return nil, ErrMissingReturnReference
	}
	requested := make(map[uuid.UUID]decimal.Decimal, len(lines))
	for _, line := range lines {
		if line.Quantity.LessThanOrEqual(decimal.Zero) {
			return nil, ErrExceedsReturnableQuantity
		}
		referenceID := line.InvoiceLineID
		if referenceID == uuid.Nil {
			referenceID = line.OrderLineID
		}
		if referenceID == uuid.Nil {
			return nil, ErrMissingReturnReference
		}
		requested[referenceID] = requested[referenceID].Add(line.Quantity)
	}
	for referenceID, quantity := range requested {
		available := returnable[referenceID].Sub(previouslyReturned[referenceID])
		if quantity.GreaterThan(available) {
			return nil, ErrExceedsReturnableQuantity
		}
	}
	return &SalesReturn{ID: id, TenantID: tenant, CompanyID: company, OriginalInvoiceID: invoice, DeliveryID: delivery, ReturnNumber: number, Status: "Requested", Reason: reason, Lines: append([]ReturnLine(nil), lines...)}, nil
}

func (r *SalesReturn) Approve() error {
	if r.Status != "Requested" {
		return ErrInvalidReturnTransition
	}
	r.Status = "Approved"
	return nil
}
func (r *SalesReturn) Inspect() error {
	if r.Status != "Approved" {
		return ErrInvalidReturnTransition
	}
	r.Status = "Inspected"
	return nil
}
func (r *SalesReturn) Complete() error {
	if r.Status != "Inspected" {
		return ErrInvalidReturnTransition
	}
	r.Status = "Completed"
	return nil
}
func (r *SalesReturn) Reject() error {
	if r.Status != "Requested" && r.Status != "Approved" && r.Status != "Inspected" {
		return ErrInvalidReturnTransition
	}
	r.Status = "Rejected"
	return nil
}
