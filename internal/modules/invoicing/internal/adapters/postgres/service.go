package postgres

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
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
	uow            db.UnitOfWork
	bus            eventbus.EventBus
	audit          audit.AuditRecorder
	orderReader    orders.OrderReader
	customerReader customers.CustomerReader
	authorizer     security.Authorizer
}

type orderLineSnapshot struct {
	product                                                   uuid.UUID
	ordered, delivered, invoiced, price, discountPct, taxRate decimal.Decimal
}

func NewService(
	uow db.UnitOfWork,
	bus eventbus.EventBus,
	recorder audit.AuditRecorder,
	orderReader orders.OrderReader,
	customerReader customers.CustomerReader,
	authorizer security.Authorizer,
) *postgresInvoicingService {
	if authorizer == nil {
		authorizer = security.NewAuthorizer()
	}
	if customerReader == nil {
		customerReader = customers.NewPostgresCustomerReader()
	}
	if orderReader == nil {
		orderReader = orders.NewPostgresOrderReader(customerReader, nil)
	}
	return &postgresInvoicingService{
		uow: uow, bus: bus, audit: recorder,
		orderReader: orderReader, customerReader: customerReader, authorizer: authorizer,
	}
}

func cloneInvoice(i *SalesInvoice) *SalesInvoice {
	copy := *i
	copy.Lines = append([]InvoiceLine(nil), i.Lines...)
	return &copy
}

func buildInvoiceCommercialPayload(ctx context.Context, tx db.Tx, invoice *SalesInvoice, orderReader orders.OrderReader) (map[string]any, error) {
	if orderReader == nil {
		return nil, fmt.Errorf("order reader is required")
	}
	order, err := orderReader.GetOrderSnapshotTx(ctx, tx, invoice.TenantID, invoice.CompanyID, invoice.OrderID)
	if err != nil {
		return nil, err
	}
	orderLines := make(map[uuid.UUID]orders.OrderLine, len(order.Lines))
	for _, line := range order.Lines {
		orderLines[line.ID] = line
	}
	lines := make([]map[string]string, 0, len(invoice.Lines))
	taxes := make([]map[string]string, 0)
	discounts := make([]map[string]string, 0)
	orderLineUpdates := make([]map[string]string, 0, len(invoice.Lines))
	for _, invoiceLine := range invoice.Lines {
		orderLine, ok := orderLines[invoiceLine.OrderLineID]
		if !ok || orderLine.ItemRef == "" || orderLine.UOMCode == "" {
			return nil, fmt.Errorf("invoice line %s is missing order or catalog data", invoiceLine.ID)
		}
		base := invoiceLine.Quantity.Mul(invoiceLine.UnitPrice).Round(4)
		if !base.Sub(invoiceLine.Discount).Equal(invoiceLine.NetAmount) {
			return nil, fmt.Errorf("invoice line %s has inconsistent net amount", invoiceLine.ID)
		}
		taxCode := orderLine.TaxCode
		if (!invoiceLine.Tax.IsZero() || !orderLine.TaxRate.IsZero()) && taxCode == "" {
			return nil, fmt.Errorf("invoice line %s is missing tax_code", invoiceLine.ID)
		}
		lines = append(lines, map[string]string{
			"line_id": invoiceLine.ID.String(), "item_ref": orderLine.ItemRef, "description": orderLine.ProductName,
			"quantity": invoiceLine.Quantity.String(), "unit": orderLine.UOMCode, "unit_price": invoiceLine.UnitPrice.String(),
			"net_amount": invoiceLine.NetAmount.String(),
		})
		if !invoiceLine.Tax.IsZero() || !orderLine.TaxRate.IsZero() {
			taxes = append(taxes, map[string]string{"tax_code": taxCode, "rate": orderLine.TaxRate.Div(decimal.NewFromInt(100)).String(), "amount": invoiceLine.Tax.String()})
		}
		if !invoiceLine.Discount.IsZero() {
			discounts = append(discounts, map[string]string{"line_id": invoiceLine.ID.String(), "amount": invoiceLine.Discount.String()})
		}
		orderLineUpdates = append(orderLineUpdates, map[string]string{
			"order_line_id": invoiceLine.OrderLineID.String(),
			"quantity":      invoiceLine.Quantity.String(),
		})
	}
	if len(lines) == 0 || order.CustomerRef == "" {
		return nil, fmt.Errorf("invoice commercial payload requires customer and lines")
	}
	return map[string]any{
		"invoice_id": invoice.ID.String(), "invoice_number": invoice.InvoiceNumber,
		"order_id": invoice.OrderID, "customer_id": invoice.CustomerID.String(),
		"document_id": invoice.InvoiceNumber, "customer_ref": order.CustomerRef, "currency": invoice.Currency,
		"lines": lines, "taxes": taxes, "discounts": discounts,
		"subtotal": invoice.Subtotal.String(), "discount": invoice.DiscountTotal.String(),
		"tax": invoice.TaxTotal.String(), "total": invoice.Total.String(),
		"tenant_id": invoice.TenantID.String(), "company_id": invoice.CompanyID.String(),
		"order_line_updates": orderLineUpdates,
	}, nil
}

func (s *postgresInvoicingService) CreateInvoice(ctx context.Context, invoice *SalesInvoice, policy string, quantitySnapshots ...map[uuid.UUID]decimal.Decimal) (*SalesInvoice, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if err := s.authorizer.Authorize(ctx, "sales.create"); err != nil {
		return nil, err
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
	var ordered, delivered, previously map[uuid.UUID]decimal.Decimal
	if len(quantitySnapshots) > 0 {
		ordered = quantitySnapshots[0]
	}
	if len(quantitySnapshots) > 1 {
		delivered = quantitySnapshots[1]
	}
	if len(quantitySnapshots) > 2 {
		previously = quantitySnapshots[2]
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
		order, err := s.orderReader.GetOrderSnapshotTx(ctx, tx, auth.TenantID, auth.CompanyID, invoice.OrderID)
		if err != nil {
			return err
		}
		if order.OrderStatus != "Confirmed" || (invoice.CustomerID != uuid.Nil && invoice.CustomerID != order.CustomerID) ||
			(invoice.Currency != "" && !strings.EqualFold(strings.TrimSpace(invoice.Currency), strings.TrimSpace(order.Currency))) {
			return ErrExceedsOrderedQuantity
		}
		invoice.CustomerID = order.CustomerID
		invoice.Currency = strings.TrimSpace(order.Currency)
		policy = string(order.InvoicingPolicy)
		for _, line := range order.Lines {
			snapshot := orderLineSnapshot{
				product: line.ProductID, ordered: line.OrderedQuantity, delivered: line.DeliveredQuantity,
				invoiced: line.InvoicedQuantity, price: line.UnitPrice,
				discountPct: line.LineDiscountPct, taxRate: line.TaxRate,
			}
			snapshots[line.ID] = snapshot
			orderedQty[line.ID] = snapshot.ordered
			deliveredQty[line.ID] = snapshot.delivered
			previous[line.ID] = snapshot.invoiced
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
	if err := s.authorizer.Authorize(ctx, "sales.approve"); err != nil {
		return nil, err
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
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if err := s.authorizer.CheckSegregationOfDuties(ctx, "approve_invoice", i.CreatedBy); err != nil {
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
		lineRows, err := tx.Query(ctx, `
			SELECT id,order_line_id,product_id,quantity,unit_price,discount,tax,net_amount
			FROM sales_invoice_lines WHERE invoice_id=$1`, id)
		if err != nil {
			return err
		}
		defer lineRows.Close()
		type invoicedOrderLine struct {
			id  uuid.UUID
			qty decimal.Decimal
		}
		invoicedLines := make([]invoicedOrderLine, 0)
		for lineRows.Next() {
			line := InvoiceLine{}
			if err := lineRows.Scan(&line.ID, &line.OrderLineID, &line.ProductID, &line.Quantity,
				&line.UnitPrice, &line.Discount, &line.Tax, &line.NetAmount); err != nil {
				lineRows.Close()
				return err
			}
			if line.OrderLineID != uuid.Nil {
				invoicedLines = append(invoicedLines, invoicedOrderLine{id: line.OrderLineID, qty: line.Quantity})
			}
			i.Lines = append(i.Lines, line)
		}
		if err := lineRows.Err(); err != nil {
			lineRows.Close()
			return err
		}
		lineRows.Close()
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: i.TenantID, CompanyID: i.CompanyID, AggregateType: "sales_invoice", AggregateID: id,
				FromStatus: before, ToStatus: "COMMERCIAL_POSTED", ActorID: approver, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		if s.bus != nil {
			payload, err := buildInvoiceCommercialPayload(ctx, tx, i, s.orderReader)
			if err != nil {
				return err
			}
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "InvoiceCommercialPosted", TenantID: i.TenantID, CompanyID: i.CompanyID, AggregateID: id, Payload: payload}); err != nil {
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
	if err := s.authorizer.Authorize(ctx, "sales.modify"); err != nil {
		return nil, err
	}
	if note == nil {
		return nil, ErrMissingOriginalInvoice
	}
	if err := domain.ValidateInvoiceAdjustmentLines(note.Lines); err != nil {
		return nil, err
	}
	if note.ID == uuid.Nil {
		note.ID = uuid.New()
	}
	var result *CreditNote
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT customer_id,company_id,currency,total,commercial_status
			FROM sales_invoices
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3
			FOR UPDATE`, note.OriginalInvoiceID, auth.TenantID, auth.CompanyID)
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
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if customer != note.CustomerID || company != auth.CompanyID || note.Currency != currency || commercialStatus != "COMMERCIAL_POSTED" || note.Total.LessThanOrEqual(decimal.Zero) {
			return ErrMissingOriginalInvoice
		}
		customerRef, err := s.customerReader.GetCustomerRef(ctx, tx, auth.TenantID, auth.CompanyID, customer)
		if err != nil {
			return err
		}
		adjustment, err := prepareInvoiceAdjustment(ctx, tx, s.orderReader, note.OriginalInvoiceID, auth.TenantID, auth.CompanyID, note.Lines, true)
		if err != nil {
			return err
		}
		if !adjustment.total.Equal(note.Total) {
			return fmt.Errorf("credit note total %s does not match line total %s", note.Total, adjustment.total)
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
		if err := sumRows.Err(); err != nil {
			sumRows.Close()
			return err
		}
		sumRows.Close()
		if credited.Add(note.Total).GreaterThan(invoiceTotal) {
			return ErrCreditExceedsInvoice
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO credit_notes(id,tenant_id,company_id,customer_id,original_invoice_id,credit_note_number,
			 commercial_status,accounting_status,currency,subtotal,discount_total,tax_total,total)
			VALUES ($1,$2,$3,$4,$5,$6,'COMMERCIAL_POSTED','PENDING',$7,$8,$9,$10,$11)`,
			note.ID, auth.TenantID, auth.CompanyID, note.CustomerID, note.OriginalInvoiceID, note.CreditNoteNumber, note.Currency,
			adjustment.subtotal, adjustment.discount, adjustment.tax, adjustment.total); err != nil {
			return err
		}
		if err := persistInvoiceAdjustment(ctx, tx, "credit_note_lines", "credit_note_id", note.ID, adjustment.lines); err != nil {
			return err
		}
		if s.bus != nil {
			payload := adjustment.wirePayload("credit_note_id", note.ID, note.CreditNoteNumber, note.OriginalInvoiceID, customerRef, currency)
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "CreditNoteIssued", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: note.ID, Payload: payload}); err != nil {
				return err
			}
		}
		note.CommercialStatus = "COMMERCIAL_POSTED"
		note.Total = adjustment.total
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
	if err := s.authorizer.Authorize(ctx, "sales.modify"); err != nil {
		return nil, err
	}
	if note == nil || note.OriginalInvoiceID == uuid.Nil || note.Total.LessThanOrEqual(decimal.Zero) {
		return nil, ErrMissingOriginalInvoice
	}
	if err := domain.ValidateInvoiceAdjustmentLines(note.Lines); err != nil {
		return nil, err
	}
	if note.ID == uuid.Nil {
		note.ID = uuid.New()
	}
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT customer_id,currency,commercial_status
			FROM sales_invoices
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3
			FOR UPDATE`,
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
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if customer != note.CustomerID || currency != note.Currency || status != "COMMERCIAL_POSTED" {
			return ErrMissingOriginalInvoice
		}
		customerRef, err := s.customerReader.GetCustomerRef(ctx, tx, auth.TenantID, auth.CompanyID, customer)
		if err != nil {
			return err
		}
		adjustment, err := prepareInvoiceAdjustment(ctx, tx, s.orderReader, note.OriginalInvoiceID, auth.TenantID, auth.CompanyID, note.Lines, false)
		if err != nil {
			return err
		}
		if !adjustment.total.Equal(note.Total) {
			return fmt.Errorf("debit note total %s does not match line total %s", note.Total, adjustment.total)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO debit_notes(id,tenant_id,company_id,customer_id,original_invoice_id,debit_note_number,
			 commercial_status,accounting_status,currency,subtotal,discount_total,tax_total,total)
			VALUES ($1,$2,$3,$4,$5,$6,'COMMERCIAL_POSTED','PENDING',$7,$8,$9,$10,$11)`,
			note.ID, auth.TenantID, auth.CompanyID, note.CustomerID, note.OriginalInvoiceID, note.DebitNoteNumber, note.Currency,
			adjustment.subtotal, adjustment.discount, adjustment.tax, adjustment.total); err != nil {
			return err
		}
		if err := persistInvoiceAdjustment(ctx, tx, "debit_note_lines", "debit_note_id", note.ID, adjustment.lines); err != nil {
			return err
		}
		if s.bus != nil {
			payload := adjustment.wirePayload("debit_note_id", note.ID, note.DebitNoteNumber, note.OriginalInvoiceID, customerRef, currency)
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "DebitNoteIssued", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: note.ID, Payload: payload}); err != nil {
				return err
			}
		}
		note.Total = adjustment.total
		return nil
	})
	if err != nil {
		return nil, err
	}
	note.CommercialStatus = "COMMERCIAL_POSTED"
	return note, nil
}
func (s *postgresInvoicingService) ListInvoices(ctx context.Context, status string, page, pageSize int) ([]*SalesInvoice, int, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, 0, security.ErrUnauthorized
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}
	items := make([]*SalesInvoice, 0)
	var total int
	offset := (page - 1) * pageSize
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		where := "tenant_id=$1 AND company_id=$2"
		args := []any{auth.TenantID, auth.CompanyID}
		if status != "" {
			where += " AND commercial_status=$3"
			args = append(args, status)
		}
		countRows, err := tx.Query(ctx, "SELECT count(*) FROM sales_invoices WHERE "+where, args...)
		if err != nil {
			return err
		}
		if countRows.Next() {
			if err := countRows.Scan(&total); err != nil {
				countRows.Close()
				return err
			}
		}
		countRows.Close()
		listArgs := append(append([]any(nil), args...), pageSize, offset)
		rows, err := tx.Query(ctx, `SELECT id,tenant_id,company_id,customer_id,order_id,invoice_number,currency,commercial_status,accounting_status,subtotal,discount_total,tax_total,total,coalesce(created_by,'00000000-0000-0000-0000-000000000000'::uuid) FROM sales_invoices WHERE `+where+` ORDER BY created_at DESC,id LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2), listArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			i := &SalesInvoice{}
			if err := rows.Scan(&i.ID, &i.TenantID, &i.CompanyID, &i.CustomerID, &i.OrderID, &i.InvoiceNumber, &i.Currency, &i.CommercialStatus, &i.AccountingStatus, &i.Subtotal, &i.DiscountTotal, &i.TaxTotal, &i.Total, &i.CreatedBy); err != nil {
				return err
			}
			items = append(items, i)
		}
		return rows.Err()
	})
	return items, total, err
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

type preparedAdjustmentLine struct {
	id            uuid.UUID
	invoiceLineID uuid.UUID
	quantity      decimal.Decimal
	unitPrice     decimal.Decimal
	discount      decimal.Decimal
	tax           decimal.Decimal
	netAmount     decimal.Decimal
	wireLine      map[string]string
	wireTax       map[string]string
}

type preparedInvoiceAdjustment struct {
	lines     []preparedAdjustmentLine
	taxes     []map[string]string
	discounts []map[string]string
	subtotal  decimal.Decimal
	discount  decimal.Decimal
	tax       decimal.Decimal
	total     decimal.Decimal
}

func prepareInvoiceAdjustment(
	ctx context.Context,
	tx db.Tx,
	orderReader orders.OrderReader,
	invoiceID, tenantID, companyID uuid.UUID,
	requested []domain.InvoiceAdjustmentLine,
	credit bool,
) (preparedInvoiceAdjustment, error) {
	if err := domain.ValidateInvoiceAdjustmentLines(requested); err != nil {
		return preparedInvoiceAdjustment{}, err
	}
	quantities := make(map[uuid.UUID]decimal.Decimal, len(requested))
	lineIDs := make([]uuid.UUID, 0, len(requested))
	for _, line := range requested {
		if _, ok := quantities[line.InvoiceLineID]; !ok {
			lineIDs = append(lineIDs, line.InvoiceLineID)
		}
		quantities[line.InvoiceLineID] = quantities[line.InvoiceLineID].Add(line.Quantity)
	}
	prepared := preparedInvoiceAdjustment{
		lines:     make([]preparedAdjustmentLine, 0, len(lineIDs)),
		taxes:     make([]map[string]string, 0, len(lineIDs)),
		discounts: make([]map[string]string, 0, len(lineIDs)),
	}
	headerRows, err := tx.Query(ctx, `SELECT order_id FROM sales_invoices WHERE id=$1 AND tenant_id=$2 AND company_id=$3`,
		invoiceID, tenantID, companyID)
	if err != nil {
		return preparedInvoiceAdjustment{}, err
	}
	if !headerRows.Next() {
		headerRows.Close()
		return preparedInvoiceAdjustment{}, fmt.Errorf("invoice %s not found", invoiceID)
	}
	var orderID uuid.UUID
	if err := headerRows.Scan(&orderID); err != nil {
		headerRows.Close()
		return preparedInvoiceAdjustment{}, err
	}
	headerRows.Close()
	order, err := orderReader.GetOrderSnapshotTx(ctx, tx, tenantID, companyID, orderID)
	if err != nil {
		return preparedInvoiceAdjustment{}, err
	}
	orderLines := make(map[uuid.UUID]orders.OrderLine, len(order.Lines))
	for _, line := range order.Lines {
		orderLines[line.ID] = line
	}
	for _, invoiceLineID := range lineIDs {
		rows, err := tx.Query(ctx, `
			SELECT order_line_id,quantity,unit_price,discount,tax
			FROM sales_invoice_lines WHERE id=$1 AND invoice_id=$2`,
			invoiceLineID, invoiceID)
		if err != nil {
			return preparedInvoiceAdjustment{}, err
		}
		if !rows.Next() {
			rows.Close()
			return preparedInvoiceAdjustment{}, fmt.Errorf("invoice line %s is not part of invoice %s", invoiceLineID, invoiceID)
		}
		var orderLineID uuid.UUID
		var sourceQuantity, unitPrice, sourceDiscount, sourceTax decimal.Decimal
		err = rows.Scan(&orderLineID, &sourceQuantity, &unitPrice, &sourceDiscount, &sourceTax)
		if err == nil {
			err = rows.Err()
		}
		rows.Close()
		if err != nil {
			return preparedInvoiceAdjustment{}, err
		}
		orderLine, exists := orderLines[orderLineID]
		if !exists || orderLine.ItemRef == "" || orderLine.UOMCode == "" || sourceQuantity.LessThanOrEqual(decimal.Zero) {
			return preparedInvoiceAdjustment{}, fmt.Errorf("invoice line %s lacks item, unit, or quantity data", invoiceLineID)
		}
		itemRef, description, unit, taxCode, taxRate := orderLine.ItemRef, orderLine.ProductName, orderLine.UOMCode, orderLine.TaxCode, orderLine.TaxRate
		quantity := quantities[invoiceLineID]
		if credit {
			creditedRows, err := tx.Query(ctx, `
				SELECT COALESCE(SUM(quantity),0) FROM credit_note_lines WHERE invoice_line_id=$1`,
				invoiceLineID)
			if err != nil {
				return preparedInvoiceAdjustment{}, err
			}
			var credited decimal.Decimal
			if !creditedRows.Next() {
				creditedRows.Close()
				return preparedInvoiceAdjustment{}, fmt.Errorf("failed to read credited quantity for invoice line %s", invoiceLineID)
			}
			err = creditedRows.Scan(&credited)
			if err == nil {
				err = creditedRows.Err()
			}
			creditedRows.Close()
			if err != nil {
				return preparedInvoiceAdjustment{}, err
			}
			if credited.Add(quantity).GreaterThan(sourceQuantity) {
				return preparedInvoiceAdjustment{}, domain.ErrCreditExceedsInvoice
			}
		}
		base := quantity.Mul(unitPrice).Round(4)
		discount := sourceDiscount.Div(sourceQuantity).Mul(quantity).Round(4)
		tax := sourceTax.Div(sourceQuantity).Mul(quantity).Round(4)
		netAmount := base.Sub(discount).Round(4)
		if (!tax.IsZero() || !taxRate.IsZero()) && taxCode == "" {
			return preparedInvoiceAdjustment{}, fmt.Errorf("invoice line %s is missing tax_code", invoiceLineID)
		}
		lineID := uuid.New()
		line := preparedAdjustmentLine{
			id: lineID, invoiceLineID: invoiceLineID, quantity: quantity,
			unitPrice: unitPrice, discount: discount, tax: tax, netAmount: netAmount,
			wireLine: map[string]string{
				"line_id": lineID.String(), "item_ref": itemRef, "description": description,
				"quantity": quantity.String(), "unit": unit, "unit_price": unitPrice.String(),
				"net_amount": base.String(),
			},
			wireTax: map[string]string{
				"tax_code": taxCode, "rate": taxRate.Div(decimal.NewFromInt(100)).String(), "amount": tax.String(),
			},
		}
		prepared.lines = append(prepared.lines, line)
		prepared.subtotal = prepared.subtotal.Add(base)
		prepared.discount = prepared.discount.Add(discount)
		prepared.tax = prepared.tax.Add(tax)
		if !tax.IsZero() || !taxRate.IsZero() {
			prepared.taxes = append(prepared.taxes, line.wireTax)
		}
		if !discount.IsZero() {
			prepared.discounts = append(prepared.discounts, map[string]string{
				"reason": "invoice adjustment", "amount": discount.String(),
			})
		}
	}
	prepared.total = prepared.subtotal.Sub(prepared.discount).Add(prepared.tax).Round(4)
	return prepared, nil
}

func (adjustment preparedInvoiceAdjustment) wirePayload(
	noteIDField string,
	noteID uuid.UUID,
	documentID string,
	invoiceID uuid.UUID,
	customerRef, currency string,
) map[string]any {
	lines := make([]map[string]string, 0, len(adjustment.lines))
	for _, line := range adjustment.lines {
		lines = append(lines, line.wireLine)
	}
	payload := map[string]any{
		"document_id":         documentID,
		"original_invoice_id": invoiceID.String(), "customer_ref": customerRef, "currency": currency,
		"lines": lines, "taxes": adjustment.taxes, "discounts": adjustment.discounts,
		"subtotal": adjustment.subtotal.String(), "discount": adjustment.discount.String(),
		"tax": adjustment.tax.String(), "total": adjustment.total.String(),
	}
	if noteIDField == "credit_note_id" || noteIDField == "debit_note_id" {
		payload[noteIDField] = noteID.String()
	}
	return payload
}

func persistInvoiceAdjustment(
	ctx context.Context,
	tx db.Tx,
	table, parentColumn string,
	noteID uuid.UUID,
	lines []preparedAdjustmentLine,
) error {
	if table != "credit_note_lines" && table != "debit_note_lines" {
		return fmt.Errorf("unsupported invoice adjustment table %q", table)
	}
	if parentColumn != "credit_note_id" && parentColumn != "debit_note_id" {
		return fmt.Errorf("unsupported invoice adjustment parent column %q", parentColumn)
	}
	query := fmt.Sprintf(`
		INSERT INTO %s (id,%s,invoice_line_id,quantity,unit_price,discount,tax,net_amount)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`, table, parentColumn)
	for _, line := range lines {
		if _, err := tx.Exec(ctx, query, line.id, noteID, line.invoiceLineID, line.quantity,
			line.unitPrice, line.discount, line.tax, line.netAmount); err != nil {
			return err
		}
	}
	return nil
}
