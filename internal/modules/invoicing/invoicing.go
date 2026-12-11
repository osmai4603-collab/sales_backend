package invoicing

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	postgresadapter "github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/adapters/postgres"
	invoicingapplication "github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/application"
	invoicingcontracts "github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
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
	CreateInvoice(ctx context.Context, invoice *SalesInvoice, policy string, quantitySnapshots ...map[uuid.UUID]decimal.Decimal) (*SalesInvoice, error)
	ApproveAndPostInvoice(ctx context.Context, id, approver uuid.UUID) (*SalesInvoice, error)
	IssueCreditNote(ctx context.Context, note *CreditNote, original *SalesInvoice) (*CreditNote, error)
	IssueDebitNote(ctx context.Context, note *DebitNote) (*DebitNote, error)
	GetInvoiceSummary(ctx context.Context, id uuid.UUID) (*SalesInvoice, error)
	ListInvoices(ctx context.Context, status string, page, pageSize int) ([]*SalesInvoice, int, error)
}

type InvoiceSnapshot = invoicingcontracts.InvoiceSnapshot
type CreditNoteSnapshot = invoicingcontracts.CreditNoteSnapshot
type InvoiceReader = invoicingcontracts.InvoiceReader

type invoicingService struct {
	mu       sync.RWMutex
	invoices map[uuid.UUID]*SalesInvoice
	credits  map[uuid.UUID]*CreditNote
	debits   map[uuid.UUID]*DebitNote
	repo     invoicingapplication.InvoiceRepository
}

func NewInvoicingService() InvoicingService {
	return &invoicingService{invoices: make(map[uuid.UUID]*SalesInvoice), credits: make(map[uuid.UUID]*CreditNote), debits: make(map[uuid.UUID]*DebitNote)}
}
func NewInvoicingServiceWithRepository(repo invoicingapplication.InvoiceRepository) InvoicingService {
	return &invoicingService{invoices: make(map[uuid.UUID]*SalesInvoice), credits: make(map[uuid.UUID]*CreditNote), debits: make(map[uuid.UUID]*DebitNote), repo: repo}
}

func NewPostgresInvoicingService(
	uow db.UnitOfWork,
	bus eventbus.EventBus,
	recorder audit.AuditRecorder,
	orderReader orders.OrderReader,
	customerReader customers.CustomerReader,
	authorizer security.Authorizer,
) InvoicingService {
	return postgresadapter.NewService(uow, bus, recorder, orderReader, customerReader, authorizer)
}

func NewPostgresInvoiceReader() InvoiceReader { return postgresadapter.NewInvoiceReader() }

// UpdateDocumentAccountingStatus updates accounting status through the invoicing module boundary.
// It is intended for integration workers consuming document accounting outcomes.
func UpdateDocumentAccountingStatus(ctx context.Context, uow db.UnitOfWork, eventType string, tenantID, companyID, documentID uuid.UUID, status string) error {
	if uow == nil {
		return fmt.Errorf("unit of work is required")
	}
	localStatus := ""
	switch status {
	case "POSTED", "NO_FINANCIAL_IMPACT":
		localStatus = "POSTED"
	case "PARTIALLY_POSTED":
		localStatus = "PARTIALLY_POSTED"
	case "RECONCILIATION_REQUIRED", "TERMINAL_FAILED":
		localStatus = "RECONCILIATION_REQUIRED"
	default:
		return nil
	}

	return postgresadapter.UpdateDocumentAccountingStatus(ctx, uow, eventType, tenantID, companyID, documentID, localStatus)
}

func RegisterReturnApprovalHandler(registrar eventbus.HandlerRegistrar, publisher eventbus.EventBus, recorder audit.AuditRecorder, customerReader customers.CustomerReader, orderReader orders.OrderReader) error {
	return postgresadapter.RegisterReturnApprovalHandler(registrar, publisher, recorder, customerReader, orderReader)
}
func (s *invoicingService) CreateInvoice(_ context.Context, invoice *SalesInvoice, policy string, quantitySnapshots ...map[uuid.UUID]decimal.Decimal) (*SalesInvoice, error) {
	ordered, delivered, previously := make(map[uuid.UUID]decimal.Decimal), make(map[uuid.UUID]decimal.Decimal), make(map[uuid.UUID]decimal.Decimal)
	if len(quantitySnapshots) > 0 {
		ordered = quantitySnapshots[0]
	}
	if len(quantitySnapshots) > 1 {
		delivered = quantitySnapshots[1]
	}
	if len(quantitySnapshots) > 2 {
		previously = quantitySnapshots[2]
	}
	created, err := (invoicingapplication.InvoiceUseCase{}).Create(invoice, policy, ordered, delivered, previously)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.invoices[created.ID] = created
	s.mu.Unlock()
	if s.repo != nil {
		if err := s.repo.Create(context.Background(), created); err != nil {
			return nil, err
		}
	}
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
func (s *invoicingService) ListInvoices(_ context.Context, status string, page, pageSize int) ([]*SalesInvoice, int, error) {
	items := make([]*SalesInvoice, 0)
	for _, invoice := range s.invoices {
		if status != "" && invoice.CommercialStatus != status {
			continue
		}
		copy := *invoice
		items = append(items, &copy)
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
