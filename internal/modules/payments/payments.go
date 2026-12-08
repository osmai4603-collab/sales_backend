package payments

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments/internal/domain"
	"github.com/shopspring/decimal"
)

type Payment = domain.Payment
type PaymentAllocation = domain.PaymentAllocation
type Refund = domain.Refund

var (
	ErrInvalidAllocationTarget  = domain.ErrInvalidAllocationTarget
	ErrExceedsInvoiceBalance    = domain.ErrExceedsInvoiceBalance
	ErrExceedsPaymentAmount     = domain.ErrExceedsPaymentAmount
	ErrExceedsRefundableBalance = domain.ErrExceedsRefundableBalance
	ErrInvalidPaymentAmount     = domain.ErrInvalidPaymentAmount
)

type PaymentService interface {
	RecordPayment(ctx context.Context, payment *Payment) (*Payment, error)
	RecordAdvance(ctx context.Context, payment *Payment) (*Payment, error)
	AllocatePayment(ctx context.Context, paymentID, allocationID, invoiceID, customerID, companyID uuid.UUID, currency, commercialStatus string, openBalance, amount decimal.Decimal) (*Payment, error)
	RecordRefund(ctx context.Context, refund *Refund, refundable decimal.Decimal) (*Refund, error)
}

type paymentService struct {
	mu          sync.Mutex
	payments    map[uuid.UUID]*Payment
	refunds     map[uuid.UUID]*Refund
	idempotency map[string]*Payment
}

func NewPaymentService() PaymentService {
	return &paymentService{payments: make(map[uuid.UUID]*Payment), refunds: make(map[uuid.UUID]*Refund), idempotency: make(map[string]*Payment)}
}

func (s *paymentService) RecordPayment(_ context.Context, payment *Payment) (*Payment, error) {
	return s.record(payment)
}
func (s *paymentService) RecordAdvance(_ context.Context, payment *Payment) (*Payment, error) {
	payment.PaymentType = "ADVANCE"
	return s.record(payment)
}
func (s *paymentService) record(payment *Payment) (*Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.idempotency[payment.IdempotencyKey]; ok {
		return clonePayment(existing), nil
	}
	created, err := domain.NewPayment(payment.ID, payment.TenantID, payment.CompanyID, payment.CustomerID, payment.PaymentType, payment.Amount, payment.Currency, payment.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	s.payments[created.ID] = created
	s.idempotency[created.IdempotencyKey] = created
	return clonePayment(created), nil
}
func (s *paymentService) AllocatePayment(_ context.Context, paymentID, allocationID, invoiceID, customerID, companyID uuid.UUID, currency, status string, openBalance, amount decimal.Decimal) (*Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[paymentID]
	if !ok {
		return nil, ErrInvalidAllocationTarget
	}
	if err := p.Allocate(allocationID, invoiceID, customerID, companyID, currency, status, openBalance, amount); err != nil {
		return nil, err
	}
	return clonePayment(p), nil
}
func (s *paymentService) RecordRefund(_ context.Context, refund *Refund, refundable decimal.Decimal) (*Refund, error) {
	created, err := domain.NewRefund(refund.ID, refund.TenantID, refund.CompanyID, refund.CustomerID, refund.PaymentID, refund.CreditNoteID, refund.Amount, refundable)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.refunds[created.ID] = created
	s.mu.Unlock()
	return created, nil
}
func clonePayment(p *Payment) *Payment {
	copy := *p
	copy.Allocations = append([]PaymentAllocation(nil), p.Allocations...)
	return &copy
}
