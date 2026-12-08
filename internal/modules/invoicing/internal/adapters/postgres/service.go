package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type SalesInvoice = domain.SalesInvoice
type InvoiceLine = domain.InvoiceLine
type CreditNote = domain.CreditNote
type DebitNote = domain.DebitNote

var (
	ErrInvalidInvoiceLines      = domain.ErrInvalidInvoiceLines
	ErrExceedsDeliveredQuantity = domain.ErrExceedsDeliveredQuantity
	ErrExceedsOrderedQuantity   = domain.ErrExceedsOrderedQuantity
	ErrInvalidInvoiceTotals     = domain.ErrInvalidInvoiceTotals
	ErrMissingOriginalInvoice   = domain.ErrMissingOriginalInvoice
	ErrCreditExceedsInvoice     = domain.ErrCreditExceedsInvoice
	ErrSegregationOfDuties      = domain.ErrSegregationOfDuties
)

type postgresInvoicingService struct {
	uow   db.UnitOfWork
	bus   eventbus.EventBus
	audit audit.AuditRecorder
}

type orderLineSnapshot struct {
	product                                                   uuid.UUID
	ordered, delivered, invoiced, price, discountPct, taxRate decimal.Decimal
}

func NewService(uow db.UnitOfWork, bus eventbus.EventBus, recorder audit.AuditRecorder) *postgresInvoicingService {
	return &postgresInvoicingService{uow: uow, bus: bus, audit: recorder}
}

func cloneInvoice(i *SalesInvoice) *SalesInvoice {
	copy := *i
	copy.Lines = append([]InvoiceLine(nil), i.Lines...)
	return &copy
}

func (s *postgresInvoicingService) CreateInvoice(ctx context.Context, invoice *SalesInvoice, policy string, ordered, delivered, previously map[uuid.UUID]decimal.Decimal) (*SalesInvoice, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if invoice == nil {
		return nil, ErrInvalidInvoiceLines
	}
	if invoice.OrderID == uuid.Nil {
		return nil, ErrExceedsOrderedQuantity
	}
	if invoice.ID == uuid.Nil {
		invoice.ID = uuid.New()
	}
	for i := range invoice.Lines {
		if invoice.Lines[i].ID == uuid.Nil {
			invoice.Lines[i].ID = uuid.New()
		}
	}
	var result *SalesInvoice
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		orderedQty, deliveredQty, previous := make(map[uuid.UUID]decimal.Decimal), make(map[uuid.UUID]decimal.Decimal), make(map[uuid.UUID]decimal.Decimal)
		snapshots := make(map[uuid.UUID]orderLineSnapshot)
		if ordered != nil {
			for id, qty := range ordered {
				orderedQty[id] = qty
			}
		}
		if delivered != nil {
			for id, qty := range delivered {
				deliveredQty[id] = qty
			}
		}
		if previously != nil {
			for id, qty := range previously {
				previous[id] = qty
			}
		}
		{
			orderRows, err := tx.Query(ctx, `
				SELECT customer_id,order_status,invoicing_policy,currency
				FROM sales_orders WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
				invoice.OrderID, auth.TenantID, auth.CompanyID)
			if err != nil {
				return err
			}
			if !orderRows.Next() {
				orderRows.Close()
				return ErrExceedsOrderedQuantity
			}
			var orderCustomer uuid.UUID
			var orderStatus, dbPolicy, currency string
			if err := orderRows.Scan(&orderCustomer, &orderStatus, &dbPolicy, &currency); err != nil {
				orderRows.Close()
				return err
			}
			orderRows.Close()
			if orderStatus != "Confirmed" || (invoice.CustomerID != uuid.Nil && invoice.CustomerID != orderCustomer) ||
				(invoice.Currency != "" && !strings.EqualFold(strings.TrimSpace(invoice.Currency), strings.TrimSpace(currency))) {
				return ErrExceedsOrderedQuantity
			}
			invoice.CustomerID = orderCustomer
			invoice.Currency = strings.TrimSpace(currency)
			policy = dbPolicy
			rows, err := tx.Query(ctx, `
				SELECT sol.id,sol.product_id,sol.ordered_quantity,sol.delivered_quantity,sol.invoiced_quantity,
				       sol.unit_price,sol.line_discount_pct,sol.tax_rate
				FROM sales_order_lines sol
				JOIN sales_orders so ON so.id=sol.order_id
				WHERE sol.order_id=$1 AND so.tenant_id=$2 AND so.company_id=$3 FOR UPDATE OF sol`,
				invoice.OrderID, auth.TenantID, auth.CompanyID)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id uuid.UUID
				var snapshot orderLineSnapshot
				if err := rows.Scan(&id, &snapshot.product, &snapshot.ordered, &snapshot.delivered, &snapshot.invoiced,
					&snapshot.price, &snapshot.discountPct, &snapshot.taxRate); err != nil {
					return err
				}
				snapshots[id] = snapshot
				orderedQty[id] = snapshot.ordered
				deliveredQty[id] = snapshot.delivered
				previous[id] = snapshot.invoiced
			}
			if err := rows.Err(); err != nil {
				return err
			}
		}
		if err := domain.CheckEligibility(policy, orderedQty, deliveredQty, previous, invoice.Lines); err != nil {
			return err
		}
		invoice.Subtotal, invoice.DiscountTotal, invoice.TaxTotal = decimal.Zero, decimal.Zero, decimal.Zero
		for i := range invoice.Lines {
			line := &invoice.Lines[i]
			snapshot, exists := snapshots[line.OrderLineID]
			if !exists {
				return ErrInvalidInvoiceLines
			}
			if line.ID == uuid.Nil {
				line.ID = uuid.New()
			}
			line.ProductID = snapshot.product
			line.UnitPrice = snapshot.price
			base := line.Quantity.Mul(snapshot.price).Round(4)
			line.Discount = base.Mul(snapshot.discountPct).Div(decimal.NewFromInt(100)).Round(4)
			taxable := base.Sub(line.Discount).Round(4)
			line.Tax = taxable.Mul(snapshot.taxRate).Div(decimal.NewFromInt(100)).Round(4)
			line.NetAmount = taxable
			invoice.Subtotal = invoice.Subtotal.Add(base)
			invoice.DiscountTotal = invoice.DiscountTotal.Add(line.Discount)
			invoice.TaxTotal = invoice.TaxTotal.Add(line.Tax)
		}
		invoice.Total = invoice.Subtotal.Sub(invoice.DiscountTotal).Add(invoice.TaxTotal).Round(4)
		created, err := domain.NewSalesInvoice(invoice.ID, auth.TenantID, auth.CompanyID, invoice.CustomerID, invoice.OrderID,
			invoice.InvoiceNumber, invoice.Currency, auth.UserID, invoice.Lines, invoice.Subtotal, invoice.DiscountTotal, invoice.TaxTotal, invoice.Total)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO sales_invoices
			(id,tenant_id,company_id,customer_id,order_id,invoice_number,commercial_status,accounting_status,currency,
			 subtotal,discount_total,tax_total,total,created_by)
			VALUES ($1,$2,$3,$4,$5,$6,'DRAFT','PENDING',$7,$8,$9,$10,$11,$12)`,
			created.ID, auth.TenantID, auth.CompanyID, created.CustomerID, created.OrderID, created.InvoiceNumber, created.Currency,
			created.Subtotal, created.DiscountTotal, created.TaxTotal, created.Total, auth.UserID); err != nil {
			return err
		}
		for _, line := range created.Lines {
			if _, err := tx.Exec(ctx, `
				INSERT INTO sales_invoice_lines(id,invoice_id,order_line_id,product_id,quantity,unit_price,discount,tax,net_amount)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
				line.ID, created.ID, line.OrderLineID, line.ProductID, line.Quantity, line.UnitPrice, line.Discount, line.Tax, line.NetAmount); err != nil {
				return err
			}
		}
		result = cloneInvoice(created)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *postgresInvoicingService) ApproveAndPostInvoice(ctx context.Context, id, approver uuid.UUID) (*SalesInvoice, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesInvoice
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT tenant_id,company_id,customer_id,order_id,invoice_number,currency,commercial_status,accounting_status,
			       subtotal,discount_total,tax_total,total,created_by
			FROM sales_invoices WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
			id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrMissingOriginalInvoice
		}
		i := &SalesInvoice{ID: id}
		if err := rows.Scan(&i.TenantID, &i.CompanyID, &i.CustomerID, &i.OrderID, &i.InvoiceNumber, &i.Currency,
			&i.CommercialStatus, &i.AccountingStatus, &i.Subtotal, &i.DiscountTotal, &i.TaxTotal, &i.Total, &i.CreatedBy); err != nil {
			return err
		}
		if err := security.NewAuthorizer().CheckSegregationOfDuties(ctx, "approve_invoice", i.CreatedBy); err != nil {
			return ErrSegregationOfDuties
		}
		before := i.CommercialStatus
		if err := i.ApproveAndPost(auth.UserID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE sales_invoices SET commercial_status='COMMERCIAL_POSTED',
			       posted_snapshot=jsonb_build_object('invoice',to_jsonb(sales_invoices.*),
			          'lines',(SELECT coalesce(jsonb_agg(to_jsonb(sil.*)),'[]'::jsonb) FROM sales_invoice_lines sil WHERE sil.invoice_id=sales_invoices.id)),
			       posted_by=$1,posted_at=now(),updated_at=now() WHERE id=$2`, auth.UserID, id); err != nil {
			return err
		}
		lineRows, err := tx.Query(ctx, `SELECT order_line_id,quantity FROM sales_invoice_lines WHERE invoice_id=$1`, id)
		if err != nil {
			return err
		}
		defer lineRows.Close()
		for lineRows.Next() {
			var lineID uuid.UUID
			var qty decimal.Decimal
			if err := lineRows.Scan(&lineID, &qty); err != nil {
				return err
			}
			if lineID != uuid.Nil {
				if _, err := tx.Exec(ctx, `UPDATE sales_order_lines SET invoiced_quantity=invoiced_quantity+$1 WHERE id=$2`, qty, lineID); err != nil {
					return err
				}
			}
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: i.TenantID, CompanyID: i.CompanyID, AggregateType: "sales_invoice", AggregateID: id,
				FromStatus: before, ToStatus: "COMMERCIAL_POSTED", ActorID: approver, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		if s.bus != nil {
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "InvoiceCommercialPosted", TenantID: i.TenantID, CompanyID: i.CompanyID, AggregateID: id, Payload: map[string]any{"invoice_id": id, "order_id": i.OrderID, "currency": i.Currency, "total": i.Total.String(), "subtotal": i.Subtotal.String(), "discount": i.DiscountTotal.String(), "tax": i.TaxTotal.String()}}); err != nil {
				return err
			}
		}
		result = cloneInvoice(i)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *postgresInvoicingService) IssueCreditNote(ctx context.Context, note *CreditNote, original *SalesInvoice) (*CreditNote, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if note == nil {
		return nil, ErrMissingOriginalInvoice
	}
	if note.ID == uuid.Nil {
		note.ID = uuid.New()
	}
	var result *CreditNote
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT customer_id,company_id,currency,total,commercial_status FROM sales_invoices
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`, note.OriginalInvoiceID, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrMissingOriginalInvoice
		}
		var customer, company uuid.UUID
		var currency, commercialStatus string
		var invoiceTotal decimal.Decimal
		if err := rows.Scan(&customer, &company, &currency, &invoiceTotal, &commercialStatus); err != nil {
			return err
		}
		if customer != note.CustomerID || company != auth.CompanyID || note.Currency != currency || commercialStatus != "COMMERCIAL_POSTED" || note.Total.LessThanOrEqual(decimal.Zero) {
			return ErrMissingOriginalInvoice
		}
		sumRows, err := tx.Query(ctx, `SELECT coalesce(sum(total),0) FROM credit_notes WHERE original_invoice_id=$1`, note.OriginalInvoiceID)
		if err != nil {
			return err
		}
		defer sumRows.Close()
		var credited decimal.Decimal
		if sumRows.Next() {
			if err := sumRows.Scan(&credited); err != nil {
				return err
			}
		}
		if credited.Add(note.Total).GreaterThan(invoiceTotal) {
			return ErrCreditExceedsInvoice
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO credit_notes(id,tenant_id,company_id,customer_id,original_invoice_id,credit_note_number,
			 commercial_status,accounting_status,currency,subtotal,tax_total,total)
			VALUES ($1,$2,$3,$4,$5,$6,'COMMERCIAL_POSTED','PENDING',$7,$8,$9,$10)`,
			note.ID, auth.TenantID, auth.CompanyID, note.CustomerID, note.OriginalInvoiceID, note.CreditNoteNumber, note.Currency,
			note.Total, decimal.Zero, note.Total); err != nil {
			return err
		}
		if s.bus != nil {
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "CreditNoteIssued", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: note.ID, Payload: map[string]any{"credit_note_id": note.ID, "original_invoice_id": note.OriginalInvoiceID, "currency": note.Currency, "total": note.Total.String()}}); err != nil {
				return err
			}
		}
		note.CommercialStatus = "COMMERCIAL_POSTED"
		result = note
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
func (s *postgresInvoicingService) IssueDebitNote(ctx context.Context, note *DebitNote) (*DebitNote, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if note == nil || note.OriginalInvoiceID == uuid.Nil || note.Total.LessThanOrEqual(decimal.Zero) {
		return nil, ErrMissingOriginalInvoice
	}
	if note.ID == uuid.Nil {
		note.ID = uuid.New()
	}
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT customer_id,currency,commercial_status FROM sales_invoices
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
			note.OriginalInvoiceID, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrMissingOriginalInvoice
		}
		var customer uuid.UUID
		var currency, status string
		if err := rows.Scan(&customer, &currency, &status); err != nil {
			return err
		}
		if customer != note.CustomerID || currency != note.Currency || status != "COMMERCIAL_POSTED" {
			return ErrMissingOriginalInvoice
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO debit_notes(id,tenant_id,company_id,customer_id,original_invoice_id,debit_note_number,
			 commercial_status,accounting_status,currency,subtotal,tax_total,total)
			VALUES ($1,$2,$3,$4,$5,$6,'COMMERCIAL_POSTED','PENDING',$7,$8,$9,$10)`,
			note.ID, auth.TenantID, auth.CompanyID, note.CustomerID, note.OriginalInvoiceID, note.DebitNoteNumber, note.Currency, note.Total, decimal.Zero, note.Total); err != nil {
			return err
		}
		if s.bus != nil {
			return s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "DebitNoteIssued", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: note.ID, Payload: map[string]any{"debit_note_id": note.ID, "original_invoice_id": note.OriginalInvoiceID, "currency": note.Currency, "total": note.Total.String()}})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	note.CommercialStatus = "COMMERCIAL_POSTED"
	return note, nil
}
func (s *postgresInvoicingService) GetInvoiceSummary(ctx context.Context, id uuid.UUID) (*SalesInvoice, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var i *SalesInvoice
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT customer_id,order_id,invoice_number,currency,commercial_status,accounting_status,
			       subtotal,discount_total,tax_total,total,created_by FROM sales_invoices
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3`, id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrMissingOriginalInvoice
		}
		result := &SalesInvoice{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := rows.Scan(&result.CustomerID, &result.OrderID, &result.InvoiceNumber, &result.Currency, &result.CommercialStatus, &result.AccountingStatus,
			&result.Subtotal, &result.DiscountTotal, &result.TaxTotal, &result.Total, &result.CreatedBy); err != nil {
			return err
		}
		i = cloneInvoice(result)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return i, nil
}
