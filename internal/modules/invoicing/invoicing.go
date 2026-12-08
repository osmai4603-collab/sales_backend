package invoicing

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	postgresadapter "github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/adapters/postgres"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type SalesInvoice = domain.SalesInvoice
type InvoiceLine = domain.InvoiceLine
type CreditNote = domain.CreditNote
type DebitNote = domain.DebitNote
type InvoiceAdjustmentLine = domain.InvoiceAdjustmentLine

var (
	ErrInvalidInvoiceLines      = domain.ErrInvalidInvoiceLines
	ErrExceedsDeliveredQuantity = domain.ErrExceedsDeliveredQuantity
	ErrExceedsOrderedQuantity   = domain.ErrExceedsOrderedQuantity
	ErrInvalidInvoiceTotals     = domain.ErrInvalidInvoiceTotals
	ErrInvoiceImmutable         = domain.ErrInvoiceImmutable
	ErrMissingOriginalInvoice   = domain.ErrMissingOriginalInvoice
	ErrCreditExceedsInvoice     = domain.ErrCreditExceedsInvoice
	ErrInvalidNoteLines         = domain.ErrInvalidNoteLines
	ErrSegregationOfDuties      = domain.ErrSegregationOfDuties
)

type InvoicingService interface {
	CreateInvoice(ctx context.Context, invoice *SalesInvoice, policy string, ordered, delivered, previouslyInvoiced map[uuid.UUID]decimal.Decimal) (*SalesInvoice, error)
	ApproveAndPostInvoice(ctx context.Context, id, approver uuid.UUID) (*SalesInvoice, error)
	IssueCreditNote(ctx context.Context, note *CreditNote, original *SalesInvoice) (*CreditNote, error)
	IssueDebitNote(ctx context.Context, note *DebitNote) (*DebitNote, error)
	GetInvoiceSummary(ctx context.Context, id uuid.UUID) (*SalesInvoice, error)
}
type invoicingService struct {
	mu       sync.RWMutex
	invoices map[uuid.UUID]*SalesInvoice
	credits  map[uuid.UUID]*CreditNote
	debits   map[uuid.UUID]*DebitNote
}

func NewInvoicingService() InvoicingService {
	return &invoicingService{invoices: make(map[uuid.UUID]*SalesInvoice), credits: make(map[uuid.UUID]*CreditNote), debits: make(map[uuid.UUID]*DebitNote)}
}

func NewPostgresInvoicingService(uow db.UnitOfWork, bus eventbus.EventBus, recorder audit.AuditRecorder) InvoicingService {
	return postgresadapter.NewService(uow, bus, recorder)
}

func RegisterReturnApprovalHandler(registrar eventbus.HandlerRegistrar, publisher eventbus.EventBus, recorder audit.AuditRecorder) error {
	return postgresadapter.RegisterReturnApprovalHandler(registrar, publisher, recorder)
}
func (s *invoicingService) CreateInvoice(_ context.Context, invoice *SalesInvoice, policy string, ordered, delivered, previously map[uuid.UUID]decimal.Decimal) (*SalesInvoice, error) {
	if err := domain.CheckEligibility(policy, ordered, delivered, previously, invoice.Lines); err != nil {
		return nil, err
	}
	created, err := domain.NewSalesInvoice(invoice.ID, invoice.TenantID, invoice.CompanyID, invoice.CustomerID, invoice.OrderID, invoice.InvoiceNumber, invoice.Currency, invoice.CreatedBy, invoice.Lines, invoice.Subtotal, invoice.DiscountTotal, invoice.TaxTotal, invoice.Total)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.invoices[created.ID] = created
	s.mu.Unlock()
	return cloneInvoice(created), nil
}
func (s *invoicingService) ApproveAndPostInvoice(_ context.Context, id, approver uuid.UUID) (*SalesInvoice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i, ok := s.invoices[id]
	if !ok {
		return nil, ErrMissingOriginalInvoice
	}
	if err := i.ApproveAndPost(approver); err != nil {
		return nil, err
	}
	return cloneInvoice(i), nil
}
func (s *invoicingService) IssueCreditNote(_ context.Context, note *CreditNote, original *SalesInvoice) (*CreditNote, error) {
	if note == nil || original == nil || note.OriginalInvoiceID != original.ID ||
		note.CustomerID != original.CustomerID || note.CompanyID != original.CompanyID ||
		note.Total.LessThanOrEqual(decimal.Zero) {
		return nil, ErrMissingOriginalInvoice
	}
	_, _, _, calculatedTotal, err := domain.InvoiceAdjustmentTotals(original, note.Lines, true)
	if err != nil {
		return nil, err
	}
	if !calculatedTotal.Equal(note.Total) {
		return nil, ErrInvalidInvoiceTotals
	}
	total := decimal.Zero
	for _, n := range s.credits {
		if n.OriginalInvoiceID == original.ID {
			total = total.Add(n.Total)
		}
	}
	if total.Add(note.Total).GreaterThan(original.Total) {
		return nil, ErrCreditExceedsInvoice
	}
	note.CommercialStatus = "COMMERCIAL_POSTED"
	s.mu.Lock()
	s.credits[note.ID] = note
	s.mu.Unlock()
	return note, nil
}
func (s *invoicingService) IssueDebitNote(_ context.Context, note *DebitNote) (*DebitNote, error) {
	if note == nil || note.OriginalInvoiceID == uuid.Nil {
		return nil, ErrMissingOriginalInvoice
	}
	s.mu.RLock()
	original, ok := s.invoices[note.OriginalInvoiceID]
	s.mu.RUnlock()
	if !ok {
		return nil, ErrMissingOriginalInvoice
	}
	_, _, _, calculatedTotal, err := domain.InvoiceAdjustmentTotals(original, note.Lines, false)
	if err != nil {
		return nil, err
	}
	if !calculatedTotal.Equal(note.Total) {
		return nil, ErrInvalidInvoiceTotals
	}
	s.mu.Lock()
	s.debits[note.ID] = note
	s.mu.Unlock()
	return note, nil
}
func (s *invoicingService) GetInvoiceSummary(_ context.Context, id uuid.UUID) (*SalesInvoice, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, ok := s.invoices[id]
	if !ok {
		return nil, ErrMissingOriginalInvoice
	}
	return cloneInvoice(i), nil
}
func cloneInvoice(i *SalesInvoice) *SalesInvoice {
	copy := *i
	copy.Lines = append([]InvoiceLine(nil), i.Lines...)
	return &copy
}
