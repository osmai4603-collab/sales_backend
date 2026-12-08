package quotations

import (
	"context"
	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/quotations/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/clock"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"time"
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
func NewPostgresQuotationService(uow db.UnitOfWork, c clock.Clock) QuotationService {
	if c == nil {
		c = clock.SystemClock{}
	}
	return &postgresQuotationService{uow: uow, clock: c}
}

type postgresQuotationService struct {
	uow   db.UnitOfWork
	clock clock.Clock
}

func quotationScope(ctx context.Context) (uuid.UUID, uuid.UUID, error) {
	auth, ok := security.FromContext(ctx)
	if !ok || auth.TenantID == uuid.Nil || auth.CompanyID == uuid.Nil {
		return uuid.Nil, uuid.Nil, security.ErrInvalidScope
	}
	return auth.TenantID, auth.CompanyID, nil
}

func (s *postgresQuotationService) CreateQuotation(ctx context.Context, quotation Quotation) (*Quotation, error) {
	tenantID, companyID, err := quotationScope(ctx)
	if err != nil {
		return nil, err
	}
	created, err := domain.NewQuotation(
		quotation.ID, tenantID, companyID, quotation.CustomerID,
		quotation.QuotationNumber, quotation.Currency, quotation.IssueDate, quotation.ValidUntil, quotation.Lines,
	)
	if err != nil {
		return nil, err
	}
	created.Subtotal, created.DiscountTotal, created.TaxTotal, created.Total =
		quotation.Subtotal, quotation.DiscountTotal, quotation.TaxTotal, quotation.Total
	if created.ID == uuid.Nil {
		created.ID = uuid.New()
	}
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		if _, err := tx.Exec(ctx, `
				INSERT INTO quotations
					(id,tenant_id,company_id,customer_id,quotation_number,status,issue_date,valid_until,currency,
					 subtotal,discount_total,tax_total,total)
				VALUES ($1,$2,$3,$4,$5,'Draft',$6,$7,$8,$9,$10,$11,$12)`,
			created.ID, tenantID, companyID, created.CustomerID, created.QuotationNumber,
			created.IssueDate, created.ValidUntil, created.Currency,
			created.Subtotal, created.DiscountTotal, created.TaxTotal, created.Total); err != nil {
			return err
		}
		for i := range created.Lines {
			line := &created.Lines[i]
			if line.ID == uuid.Nil {
				line.ID = uuid.New()
			}
			if _, err := tx.Exec(ctx, `
					INSERT INTO quotation_lines
						(id,quotation_id,product_id,uom_id,quantity,unit_price,line_discount_pct,tax_rate,line_total)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
				line.ID, created.ID, line.ProductID, line.UOMID, line.Quantity,
				line.UnitPrice, line.LineDiscountPct, line.TaxRate, line.LineTotal); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *postgresQuotationService) get(ctx context.Context, id uuid.UUID) (*Quotation, error) {
	tenantID, companyID, err := quotationScope(ctx)
	if err != nil {
		return nil, err
	}
	var q Quotation
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
				SELECT id,tenant_id,company_id,customer_id,quotation_number,status,issue_date,valid_until,currency,
				       subtotal,discount_total,tax_total,total,coalesce(converted_order_id,'00000000-0000-0000-0000-000000000000')
				FROM quotations WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
			id, tenantID, companyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrInvalidQuotationTransition
		}
		if err := rows.Scan(&q.ID, &q.TenantID, &q.CompanyID, &q.CustomerID, &q.QuotationNumber,
			&q.Status, &q.IssueDate, &q.ValidUntil, &q.Currency, &q.Subtotal, &q.DiscountTotal,
			&q.TaxTotal, &q.Total, &q.ConvertedOrderID); err != nil {
			return err
		}
		lineRows, err := tx.Query(ctx, `
				SELECT id,product_id,uom_id,quantity,unit_price,line_discount_pct,tax_rate,line_total
				FROM quotation_lines WHERE quotation_id=$1`, id)
		if err != nil {
			return err
		}
		defer lineRows.Close()
		for lineRows.Next() {
			var line QuotationLine
			if err := lineRows.Scan(&line.ID, &line.ProductID, &line.UOMID, &line.Quantity,
				&line.UnitPrice, &line.LineDiscountPct, &line.TaxRate, &line.LineTotal); err != nil {
				return err
			}
			q.Lines = append(q.Lines, line)
		}
		return lineRows.Err()
	})
	if err != nil {
		return nil, err
	}
	return &q, nil
}

func (s *postgresQuotationService) updateStatus(ctx context.Context, id uuid.UUID, transition func(*Quotation, time.Time) error) (*Quotation, error) {
	q, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := transition(q, s.clock.Now()); err != nil {
		return nil, err
	}
	tenantID, companyID, err := quotationScope(ctx)
	if err != nil {
		return nil, err
	}
	err = s.uow.WithinTx(ctx, func(tx db.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE quotations SET status=$1,updated_at=now()
				WHERE id=$2 AND tenant_id=$3 AND company_id=$4`,
			q.Status, id, tenantID, companyID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrInvalidQuotationTransition
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return q, nil
}

func (s *postgresQuotationService) SendQuotation(ctx context.Context, id uuid.UUID) (*Quotation, error) {
	return s.updateStatus(ctx, id, func(q *Quotation, now time.Time) error { return q.Send(now) })
}
func (s *postgresQuotationService) ConfirmQuotation(ctx context.Context, id uuid.UUID) (*Quotation, error) {
	return s.updateStatus(ctx, id, func(q *Quotation, now time.Time) error { return q.Confirm(now) })
}
func (s *postgresQuotationService) CancelQuotation(ctx context.Context, id uuid.UUID) (*Quotation, error) {
	return s.updateStatus(ctx, id, func(q *Quotation, _ time.Time) error { return q.Cancel() })
}
func (s *postgresQuotationService) GetQuotationSnapshot(ctx context.Context, id uuid.UUID) (*Quotation, error) {
	q, err := s.get(ctx, id)
	if err != nil {
		return nil, err
	}
	_ = q.Expire(s.clock.Now())
	copy := *q
	copy.Lines = append([]QuotationLine(nil), q.Lines...)
	return &copy, nil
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
	q, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidQuotationTransition
	}
	if err := q.Send(s.clock.Now()); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *service) ConfirmQuotation(_ context.Context, id uuid.UUID) (*Quotation, error) {
	q, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidQuotationTransition
	}
	if err := q.Confirm(s.clock.Now()); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *service) CancelQuotation(_ context.Context, id uuid.UUID) (*Quotation, error) {
	q, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidQuotationTransition
	}
	if err := q.Cancel(); err != nil {
		return nil, err
	}
	return q, nil
}

func (s *service) GetQuotationSnapshot(_ context.Context, id uuid.UUID) (*Quotation, error) {
	q, ok := s.store[id]
	if !ok {
		return nil, ErrInvalidQuotationTransition
	}
	_ = q.Expire(s.clock.Now())
	copy := *q
	copy.Lines = append([]QuotationLine(nil), q.Lines...)
	return &copy, nil
}
