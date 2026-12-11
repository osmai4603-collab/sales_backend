package application

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/quotations/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/clock"
)

type Status = domain.Status

const (
	Draft     = domain.Draft
	Sent      = domain.Sent
	Confirmed = domain.Confirmed
	Expired   = domain.Expired
	Cancelled = domain.Cancelled
	Converted = domain.Converted
)

var (
	ErrInvalidValidityDate        = domain.ErrInvalidValidityDate
	ErrQuotationExpired           = domain.ErrQuotationExpired
	ErrQuotationAlreadyConverted  = domain.ErrQuotationAlreadyConverted
	ErrInvalidQuotationTransition = domain.ErrInvalidQuotationTransition
	ErrQuotationHasNoLines        = domain.ErrQuotationHasNoLines
)

type Quotation = domain.Quotation
type QuotationLine = domain.QuotationLine

type QuotationService interface {
	CreateQuotation(ctx context.Context, quotation Quotation) (*Quotation, error)
	SendQuotation(ctx context.Context, id uuid.UUID) (*Quotation, error)
	ConfirmQuotation(ctx context.Context, id uuid.UUID) (*Quotation, error)
	CancelQuotation(ctx context.Context, id uuid.UUID) (*Quotation, error)
	GetQuotationSnapshot(ctx context.Context, id uuid.UUID) (*Quotation, error)
	ListQuotations(ctx context.Context, customerID uuid.UUID, status, query string, page, pageSize int) ([]Quotation, int, error)
}

type service struct {
	clock clock.Clock
	store map[uuid.UUID]*Quotation
}

func NewQuotationService(c clock.Clock) QuotationService {
	if c == nil {
		c = clock.SystemClock{}
	}
	return &service{clock: c, store: make(map[uuid.UUID]*Quotation)}
}

func (s *service) CreateQuotation(_ context.Context, quotation Quotation) (*Quotation, error) {
	created, err := domain.NewQuotation(
		quotation.ID, quotation.TenantID, quotation.CompanyID, quotation.CustomerID,
		quotation.QuotationNumber, quotation.Currency, quotation.IssueDate, quotation.ValidUntil, quotation.Lines,
	)
	if err != nil {
		return nil, err
	}
	created.Subtotal = quotation.Subtotal
	created.DiscountTotal = quotation.DiscountTotal
	created.TaxTotal = quotation.TaxTotal
	created.Total = quotation.Total
	s.store[created.ID] = created
	return created, nil
}

func (s *service) SendQuotation(_ context.Context, id uuid.UUID) (*Quotation, error) {
	quotation, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidQuotationTransition
	}
	if err := quotation.Send(s.clock.Now()); err != nil {
		return nil, err
	}
	return quotation, nil
}

func (s *service) ConfirmQuotation(_ context.Context, id uuid.UUID) (*Quotation, error) {
	quotation, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidQuotationTransition
	}
	if err := quotation.Confirm(s.clock.Now()); err != nil {
		return nil, err
	}
	return quotation, nil
}

func (s *service) CancelQuotation(_ context.Context, id uuid.UUID) (*Quotation, error) {
	quotation, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidQuotationTransition
	}
	if err := quotation.Cancel(); err != nil {
		return nil, err
	}
	return quotation, nil
}

func (s *service) ListQuotations(_ context.Context, customerID uuid.UUID, status, query string, page, pageSize int) ([]Quotation, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	items := make([]Quotation, 0)
	for _, quotation := range s.store {
		if customerID != uuid.Nil && quotation.CustomerID != customerID {
			continue
		}
		if status != "" && string(quotation.Status) != status {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(quotation.QuotationNumber), strings.ToLower(query)) {
			continue
		}
		copy := *quotation
		copy.Lines = append([]QuotationLine(nil), quotation.Lines...)
		items = append(items, copy)
	}
	total := len(items)
	start := (page - 1) * pageSize
	if start >= total {
		return []Quotation{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return items[start:end], total, nil
}

func (s *service) GetQuotationSnapshot(_ context.Context, id uuid.UUID) (*Quotation, error) {
	quotation, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidQuotationTransition
	}
	_ = quotation.Expire(s.clock.Now())
	copy := *quotation
	copy.Lines = append([]QuotationLine(nil), quotation.Lines...)
	return &copy, nil
}
