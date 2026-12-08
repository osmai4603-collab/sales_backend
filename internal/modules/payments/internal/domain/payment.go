package domain

import (
	"errors"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrInvalidAllocationTarget  = errors.New("allocation target is invalid")
	ErrExceedsInvoiceBalance    = errors.New("allocation exceeds invoice open balance")
	ErrExceedsPaymentAmount     = errors.New("allocations exceed payment amount")
	ErrExceedsRefundableBalance = errors.New("refund exceeds refundable balance")
	ErrInvalidPaymentAmount     = errors.New("payment amount must be positive")
)

type PaymentAllocation struct {
	ID              uuid.UUID
	InvoiceID       uuid.UUID
	AllocatedAmount decimal.Decimal
}

type Payment struct {
	ID             uuid.UUID
	TenantID       uuid.UUID
	CompanyID      uuid.UUID
	CustomerID     uuid.UUID
	PaymentType    string
	Amount         decimal.Decimal
	Currency       string
	IdempotencyKey string
	Allocations    []PaymentAllocation
}

type Refund struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	CompanyID    uuid.UUID
	CustomerID   uuid.UUID
	PaymentID    uuid.UUID
	CreditNoteID uuid.UUID
	Amount       decimal.Decimal
}

func NewPayment(id, tenant, company, customer uuid.UUID, paymentType string, amount decimal.Decimal, currency, idempotencyKey string) (*Payment, error) {
	if amount.LessThanOrEqual(decimal.Zero) || paymentType == "" || (paymentType != "PAYMENT" && paymentType != "ADVANCE") {
		return nil, ErrInvalidPaymentAmount
	}
	return &Payment{ID: id, TenantID: tenant, CompanyID: company, CustomerID: customer, PaymentType: paymentType, Amount: amount, Currency: currency, IdempotencyKey: idempotencyKey}, nil
}

func (p *Payment) Allocate(id, invoiceID, customerID, companyID uuid.UUID, currency string, commercialStatus string, openBalance, allocated decimal.Decimal) error {
	if commercialStatus != "COMMERCIAL_POSTED" || customerID != p.CustomerID || companyID != p.CompanyID || currency != p.Currency {
		return ErrInvalidAllocationTarget
	}
	var total decimal.Decimal
	for _, a := range p.Allocations {
		total = total.Add(a.AllocatedAmount)
	}
	amount := allocated
	if openBalance.LessThan(amount) {
		return ErrExceedsInvoiceBalance
	}
	if total.Add(amount).GreaterThan(p.Amount) {
		return ErrExceedsPaymentAmount
	}
	p.Allocations = append(p.Allocations, PaymentAllocation{ID: id, InvoiceID: invoiceID, AllocatedAmount: amount})
	return nil
}

func NewRefund(id, tenant, company, customer, paymentID, creditNoteID uuid.UUID, amount decimal.Decimal, refundable decimal.Decimal) (*Refund, error) {
	if amount.LessThanOrEqual(decimal.Zero) || amount.GreaterThan(refundable) {
		return nil, ErrExceedsRefundableBalance
	}
	return &Refund{ID: id, TenantID: tenant, CompanyID: company, CustomerID: customer, PaymentID: paymentID, CreditNoteID: creditNoteID, Amount: amount}, nil
}
