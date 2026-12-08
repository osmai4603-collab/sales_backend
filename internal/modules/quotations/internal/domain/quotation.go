package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

var (
	ErrInvalidValidityDate        = errors.New("quotation validity date is invalid")
	ErrQuotationExpired           = errors.New("quotation has expired")
	ErrQuotationAlreadyConverted  = errors.New("quotation already converted")
	ErrInvalidQuotationTransition = errors.New("invalid quotation state transition")
	ErrQuotationHasNoLines        = errors.New("quotation must have at least one line")
)

type Status string

const (
	Draft     Status = "Draft"
	Sent      Status = "Sent"
	Confirmed Status = "Confirmed"
	Expired   Status = "Expired"
	Cancelled Status = "Cancelled"
	Converted Status = "Converted"
)

type QuotationLine struct {
	ID              uuid.UUID
	ProductID       uuid.UUID
	UOMID           uuid.UUID
	Quantity        decimal.Decimal
	UnitPrice       decimal.Decimal
	LineDiscountPct decimal.Decimal
	TaxRate         decimal.Decimal
	LineTotal       decimal.Decimal
}

type Quotation struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	CompanyID        uuid.UUID
	CustomerID       uuid.UUID
	QuotationNumber  string
	Status           Status
	IssueDate        time.Time
	ValidUntil       time.Time
	Currency         string
	Subtotal         decimal.Decimal
	DiscountTotal    decimal.Decimal
	TaxTotal         decimal.Decimal
	Total            decimal.Decimal
	Lines            []QuotationLine
	ConvertedOrderID uuid.UUID
}

func (q *Quotation) Confirm(now time.Time) error {
	if now.After(q.ValidUntil) {
		q.Status = Expired
		return ErrQuotationExpired
	}
	if len(q.Lines) == 0 {
		return ErrQuotationHasNoLines
	}
	if q.Status != Draft && q.Status != Sent {
		return ErrInvalidQuotationTransition
	}
	q.Status = Confirmed
	return nil
}

func (q *Quotation) Send(now time.Time) error {
	if now.After(q.ValidUntil) {
		q.Status = Expired
		return ErrQuotationExpired
	}
	if q.Status != Draft {
		return ErrInvalidQuotationTransition
	}
	q.Status = Sent
	return nil
}

func (q *Quotation) Cancel() error {
	if q.Status == Converted {
		return ErrQuotationAlreadyConverted
	}
	if q.Status == Cancelled || q.Status == Expired {
		return ErrInvalidQuotationTransition
	}
	q.Status = Cancelled
	return nil
}

func (q *Quotation) Convert(orderID uuid.UUID, now time.Time) error {
	if now.After(q.ValidUntil) {
		q.Status = Expired
		return ErrQuotationExpired
	}
	if q.Status == Converted {
		return ErrQuotationAlreadyConverted
	}
	if q.Status != Confirmed {
		return ErrInvalidQuotationTransition
	}
	q.Status = Converted
	q.ConvertedOrderID = orderID
	return nil
}

func (q *Quotation) Expire(now time.Time) error {
	if !now.After(q.ValidUntil) {
		return nil
	}
	q.Status = Expired
	return nil
}

func NewQuotation(id, tenantID, companyID, customerID uuid.UUID, number, currency string, issueDate, validUntil time.Time, lines []QuotationLine) (*Quotation, error) {
	if !validUntil.After(issueDate) && !validUntil.Equal(issueDate) {
		return nil, ErrInvalidValidityDate
	}
	if len(lines) == 0 {
		return nil, ErrQuotationHasNoLines
	}
	for _, line := range lines {
		if line.Quantity.IsZero() || line.Quantity.IsNegative() ||
			line.UnitPrice.IsNegative() ||
			line.LineDiscountPct.IsNegative() || line.LineDiscountPct.GreaterThan(decimal.NewFromInt(100)) {
			return nil, ErrInvalidQuotationTransition
		}
	}
	return &Quotation{
		ID: id, TenantID: tenantID, CompanyID: companyID, CustomerID: customerID,
		QuotationNumber: number, Status: Draft, IssueDate: issueDate,
		ValidUntil: validUntil, Currency: currency, Lines: lines,
	}, nil
}
