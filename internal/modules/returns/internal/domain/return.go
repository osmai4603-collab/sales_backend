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
	ID            uuid.UUID
	InvoiceLineID uuid.UUID
	OrderLineID   uuid.UUID
	Quantity      decimal.Decimal
	UnitPrice     decimal.Decimal
	TaxRate       decimal.Decimal
	NetAmount     decimal.Decimal
}

type SalesReturn struct {
	ID                uuid.UUID
	TenantID          uuid.UUID
	CompanyID         uuid.UUID
	OriginalInvoiceID uuid.UUID
	DeliveryID        uuid.UUID
	ReturnNumber      string
	Status            string
	Reason            string
	Lines             []ReturnLine
}

func NewSalesReturn(id, tenant, company, invoice, delivery uuid.UUID, number, reason string, lines []ReturnLine, returnable map[uuid.UUID]decimal.Decimal, previouslyReturned map[uuid.UUID]decimal.Decimal) (*SalesReturn, error) {
	if invoice == uuid.Nil && delivery == uuid.Nil {
		return nil, ErrMissingReturnReference
	}
	if reason == "" || len(lines) == 0 {
		return nil, ErrMissingReturnReference
	}
	for _, line := range lines {
		if line.Quantity.LessThanOrEqual(decimal.Zero) {
			return nil, ErrExceedsReturnableQuantity
		}
		available := returnable[line.InvoiceLineID].Sub(previouslyReturned[line.InvoiceLineID])
		if line.Quantity.GreaterThan(available) {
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
