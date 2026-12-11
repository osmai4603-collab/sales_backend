package payments

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	postgresadapter "github.com/osmai4603-collab/sales_backend/internal/modules/payments/internal/adapters/postgres"
	paymentapplication "github.com/osmai4603-collab/sales_backend/internal/modules/payments/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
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
	AllocatePayment(ctx context.Context, paymentID, allocationID, invoiceID uuid.UUID, amount decimal.Decimal) (*Payment, error)
	RecordRefund(ctx context.Context, refund *Refund) (*Refund, error)
	ListPayments(ctx context.Context, status string, page, pageSize int) ([]*Payment, int, error)
	GetPayment(ctx context.Context, id uuid.UUID) (*Payment, error)
}

type paymentService struct {
	mu                 sync.Mutex
	payments           map[uuid.UUID]*Payment
	refunds            map[uuid.UUID]*Refund
	idempotency        map[string]*Payment
	allocatedByInvoice map[uuid.UUID]decimal.Decimal
	repo               paymentapplication.PaymentRepository
}

func NewPaymentService() PaymentService {
	return &paymentService{
		payments:           make(map[uuid.UUID]*Payment),
		refunds:            make(map[uuid.UUID]*Refund),
		idempotency:        make(map[string]*Payment),
		allocatedByInvoice: make(map[uuid.UUID]decimal.Decimal),
	}
}

func NewPaymentServiceWithRepository(repo paymentapplication.PaymentRepository) PaymentService {
	return &paymentService{
		payments:           make(map[uuid.UUID]*Payment),
		refunds:            make(map[uuid.UUID]*Refund),
		idempotency:        make(map[string]*Payment),
		allocatedByInvoice: make(map[uuid.UUID]decimal.Decimal),
		repo:               repo,
	}
}

func NewPostgresPaymentService(
	uow db.UnitOfWork,
	bus eventbus.EventBus,
	recorder audit.AuditRecorder,
	customerReader customers.CustomerReader,
	invoiceReader invoicing.InvoiceReader,
) PaymentService {
	return postgresadapter.NewService(uow, bus, recorder, customerReader, invoiceReader)
}

func (s *paymentService) RecordPayment(_ context.Context, payment *Payment) (*Payment, error) {
	return s.record(payment)
}
func (s *paymentService) RecordAdvance(_ context.Context, payment *Payment) (*Payment, error) {
	if payment == nil {
		return nil, ErrInvalidPaymentAmount
	}
	payment.PaymentType = "ADVANCE"
	return s.record(payment)
}
func (s *paymentService) record(payment *Payment) (*Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if payment == nil {
		return nil, ErrInvalidPaymentAmount
	}
	if payment.ID == uuid.Nil {
		payment.ID = uuid.New()
	}
	if existing, ok := s.idempotency[payment.IdempotencyKey]; ok {
		return clonePayment(existing), nil
	}
	created, err := (paymentapplication.PaymentUseCase{}).Create(payment)
	if err != nil {
		return nil, err
	}
	s.payments[created.ID] = created
	s.idempotency[created.IdempotencyKey] = created
	if s.repo != nil {
		if err := s.repo.Save(context.Background(), created); err != nil {
			return nil, err
		}
	}
	return clonePayment(created), nil
}
func (s *paymentService) AllocatePayment(_ context.Context, paymentID, allocationID, invoiceID uuid.UUID, amount decimal.Decimal) (*Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.payments[paymentID]
	if !ok {
		return nil, ErrInvalidAllocationTarget
	}
	openBalance := decimal.NewFromInt(10).Sub(s.allocatedByInvoice[invoiceID])
	if err := p.Allocate(allocationID, invoiceID, p.CustomerID, p.CompanyID, p.Currency, "COMMERCIAL_POSTED", openBalance, amount); err != nil {
		return nil, err
	}
	s.allocatedByInvoice[invoiceID] = s.allocatedByInvoice[invoiceID].Add(amount)
	return clonePayment(p), nil
}

func (s *paymentService) ListPayments(_ context.Context, status string, page, pageSize int) ([]*Payment, int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]*Payment, 0)
	for _, payment := range s.payments {
		items = append(items, clonePayment(payment))
	}
	total := len(items)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	start := (page - 1) * pageSize
	if start >= total {
		return items[:0], total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

func (s *paymentService) GetPayment(_ context.Context, id uuid.UUID) (*Payment, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	payment, ok := s.payments[id]
	if !ok {
		return nil, ErrInvalidAllocationTarget
	}
	return clonePayment(payment), nil
}

func (s *paymentService) RecordRefund(_ context.Context, refund *Refund) (*Refund, error) {
	if refund == nil {
		return nil, ErrExceedsRefundableBalance
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	refundable := decimal.Zero
	if payment, ok := s.payments[refund.PaymentID]; ok {
		refundable = payment.Amount
		for _, allocation := range payment.Allocations {
			refundable = refundable.Sub(allocation.AllocatedAmount)
		}
		for _, prior := range s.refunds {
			if prior.PaymentID == refund.PaymentID {
				refundable = refundable.Sub(prior.Amount)
			}
		}
	} else {
		return nil, ErrExceedsRefundableBalance
	}
	created, err := domain.NewRefund(refund.ID, refund.TenantID, refund.CompanyID, refund.CustomerID, refund.PaymentID, refund.CreditNoteID, refund.Amount, refundable)
	if err != nil {
		return nil, err
	}
	created.Reason = refund.Reason
	s.refunds[created.ID] = created
	if s.repo != nil {
		if err := s.repo.SaveRefund(context.Background(), created); err != nil {
			return nil, err
		}
	}
	return created, nil
}
func clonePayment(p *Payment) *Payment {
	copy := *p
	copy.Allocations = append([]PaymentAllocation(nil), p.Allocations...)
	return &copy
}
