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
	ID              uuid.UUID       `json:"id"`
	InvoiceID       uuid.UUID       `json:"invoice_id"`
	AllocatedAmount decimal.Decimal `json:"allocated_amount"`
}

type Payment struct {
	ID             uuid.UUID           `json:"id"`
	TenantID       uuid.UUID           `json:"tenant_id"`
	CompanyID      uuid.UUID           `json:"company_id"`
	CustomerID     uuid.UUID           `json:"customer_id"`
	PaymentType    string              `json:"payment_type"`
	Amount         decimal.Decimal     `json:"amount"`
	Currency       string              `json:"currency"`
	IdempotencyKey string              `json:"idempotency_key"`
	Allocations    []PaymentAllocation `json:"allocations"`
}

type Refund struct {
	ID           uuid.UUID       `json:"id"`
	TenantID     uuid.UUID       `json:"tenant_id"`
	CompanyID    uuid.UUID       `json:"company_id"`
	CustomerID   uuid.UUID       `json:"customer_id"`
	PaymentID    uuid.UUID       `json:"payment_id"`
	CreditNoteID uuid.UUID       `json:"credit_note_id"`
	Amount       decimal.Decimal `json:"amount"`
	Reason       string          `json:"reason"`
}

func NewPayment(id, tenant, company, customer uuid.UUID, paymentType string, amount decimal.Decimal, currency, idempotencyKey string) (*Payment, error) {
	if amount.LessThanOrEqual(decimal.Zero) || idempotencyKey == "" || paymentType == "" || (paymentType != "PAYMENT" && paymentType != "ADVANCE") {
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
