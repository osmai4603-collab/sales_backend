package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	returndomain "github.com/osmai4603-collab/sales_backend/internal/modules/returns/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type SalesReturn = returndomain.SalesReturn
type ReturnLine = returndomain.ReturnLine

var (
	ErrMissingReturnReference  = returndomain.ErrMissingReturnReference
	ErrInvalidReturnTransition = returndomain.ErrInvalidReturnTransition
)

type postgresReturnsService struct {
	uow            db.UnitOfWork
	bus            eventbus.EventBus
	audit          audit.AuditRecorder
	invoiceReader  invoicing.InvoiceReader
	deliveryReader fulfillment.DeliveryReader
	orderReader    orders.OrderReader
}

func NewService(
	uow db.UnitOfWork,
	bus eventbus.EventBus,
	recorder audit.AuditRecorder,
	invoiceReader invoicing.InvoiceReader,
	deliveryReader fulfillment.DeliveryReader,
	orderReader orders.OrderReader,
) *postgresReturnsService {
	if invoiceReader == nil {
		invoiceReader = invoicing.NewPostgresInvoiceReader()
	}
	if deliveryReader == nil {
		deliveryReader = fulfillment.NewPostgresDeliveryReader(uow)
	}
	if orderReader == nil {
		orderReader = orders.NewPostgresOrderReader(nil, nil)
	}
	return &postgresReturnsService{
		uow: uow, bus: bus, audit: recorder,
		invoiceReader: invoiceReader, deliveryReader: deliveryReader, orderReader: orderReader,
	}
}

func cloneReturn(r *SalesReturn) *SalesReturn {
	copy := *r
	copy.Lines = append([]ReturnLine(nil), r.Lines...)
	return &copy
}

func (s *postgresReturnsService) RequestReturn(ctx context.Context, ret *SalesReturn, quantitySnapshots ...map[uuid.UUID]decimal.Decimal) (*SalesReturn, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	if ret == nil {
		return nil, ErrMissingReturnReference
	}
	if ret.ID == uuid.Nil {
		ret.ID = uuid.New()
	}
	for i := range ret.Lines {
		if ret.Lines[i].ID == uuid.Nil {
			ret.Lines[i].ID = uuid.New()
		}
	}
	returnableQty, previousQty := make(map[uuid.UUID]decimal.Decimal), make(map[uuid.UUID]decimal.Decimal)
	unitPrices, discountPerUnit, taxRates := make(map[uuid.UUID]decimal.Decimal), make(map[uuid.UUID]decimal.Decimal), make(map[uuid.UUID]decimal.Decimal)
	var result *SalesReturn
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		if ret.OriginalInvoiceID == uuid.Nil && ret.DeliveryID == uuid.Nil {
			return ErrMissingReturnReference
		}
		if ret.OriginalInvoiceID != uuid.Nil {
			invoice, err := s.invoiceReader.GetInvoiceSnapshotTx(ctx, tx, auth.TenantID, auth.CompanyID, ret.OriginalInvoiceID)
			if err != nil {
				return err
			}
			for _, line := range invoice.Lines {
				returnableQty[line.ID] = line.Quantity
				unitPrices[line.ID] = line.UnitPrice
				if line.Quantity.IsPositive() {
					discountPerUnit[line.ID] = line.Discount.Div(line.Quantity)
				}
				taxable := line.Quantity.Mul(line.UnitPrice).Sub(line.Discount)
				if taxable.IsPositive() {
					taxRates[line.ID] = line.Tax.Mul(decimal.NewFromInt(100)).Div(taxable)
				}
			}
			priorRows, err := tx.Query(ctx, `
				SELECT srl.invoice_line_id,coalesce(sum(srl.quantity),0)
				FROM sales_return_lines srl
				JOIN sales_returns sr ON sr.id=srl.return_id
				WHERE sr.original_invoice_id=$1 AND sr.status!='Rejected' GROUP BY srl.invoice_line_id`,
				ret.OriginalInvoiceID)
			if err != nil {
				return err
			}
			defer priorRows.Close()
			for priorRows.Next() {
				var id uuid.UUID
				var qty decimal.Decimal
				if err := priorRows.Scan(&id, &qty); err != nil {
					return err
				}
				previousQty[id] = qty
			}
			if err := priorRows.Err(); err != nil {
				priorRows.Close()
				return err
			}
			priorRows.Close()
		} else {
			delivery, err := s.deliveryReader.GetDeliverySnapshotTx(ctx, tx, auth.TenantID, auth.CompanyID, ret.DeliveryID)
			if err != nil {
				return err
			}
			order, err := s.orderReader.GetOrderSnapshotTx(ctx, tx, auth.TenantID, auth.CompanyID, delivery.OrderID)
			if err != nil {
				return err
			}
			orderLines := make(map[uuid.UUID]orders.OrderLine, len(order.Lines))
			for _, line := range order.Lines {
				orderLines[line.ID] = line
			}
			for _, deliveryLine := range delivery.Lines {
				line, ok := orderLines[deliveryLine.OrderLineID]
				if !ok {
					return ErrMissingReturnReference
				}
				returnableQty[line.ID] = deliveryLine.Quantity
				unitPrices[line.ID] = line.UnitPrice
				discountPerUnit[line.ID] = line.UnitPrice.Mul(line.LineDiscountPct).Div(decimal.NewFromInt(100))
				taxRates[line.ID] = line.TaxRate
			}
			priorRows, err := tx.Query(ctx, `
				SELECT srl.order_line_id,coalesce(sum(srl.quantity),0)
				FROM sales_return_lines srl
				JOIN sales_returns sr ON sr.id=srl.return_id
				WHERE sr.delivery_id=$1 AND sr.status!='Rejected'
				GROUP BY srl.order_line_id`, ret.DeliveryID)
			if err != nil {
				return err
			}
			defer priorRows.Close()
			for priorRows.Next() {
				var id uuid.UUID
				var qty decimal.Decimal
				if err := priorRows.Scan(&id, &qty); err != nil {
					return err
				}
				previousQty[id] = qty
			}
			if err := priorRows.Err(); err != nil {
				priorRows.Close()
				return err
			}
			priorRows.Close()
		}
		created, err := returndomain.NewSalesReturn(ret.ID, auth.TenantID, auth.CompanyID, ret.OriginalInvoiceID, ret.DeliveryID,
			ret.ReturnNumber, ret.Reason, ret.Lines, returnableQty, previousQty)
		if err != nil {
			return err
		}
		for i := range created.Lines {
			referenceID := created.Lines[i].InvoiceLineID
			if referenceID == uuid.Nil {
				referenceID = created.Lines[i].OrderLineID
			}
			created.Lines[i].UnitPrice = unitPrices[referenceID]
			created.Lines[i].TaxRate = taxRates[referenceID]
			created.Lines[i].Discount = discountPerUnit[referenceID].Mul(created.Lines[i].Quantity).Round(4)
			taxable := created.Lines[i].Quantity.Mul(created.Lines[i].UnitPrice).Sub(created.Lines[i].Discount)
			created.Lines[i].NetAmount = taxable.Round(4)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO sales_returns(id,tenant_id,company_id,original_invoice_id,delivery_id,return_number,status,reason)
			VALUES ($1,$2,$3,$4,$5,$6,'Requested',$7)`,
			created.ID, auth.TenantID, auth.CompanyID, nullableUUID(created.OriginalInvoiceID), nullableUUID(created.DeliveryID),
			created.ReturnNumber, created.Reason); err != nil {
			return err
		}
		for _, line := range created.Lines {
			if _, err := tx.Exec(ctx, `
				INSERT INTO sales_return_lines(id,return_id,invoice_line_id,order_line_id,quantity,unit_price,discount,tax_rate,net_amount)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
				line.ID, created.ID, nullableUUID(line.InvoiceLineID), nullableUUID(line.OrderLineID),
				line.Quantity, line.UnitPrice, line.Discount, line.TaxRate, line.NetAmount); err != nil {
				return err
			}
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "sales_return", AggregateID: created.ID,
				FromStatus: "None", ToStatus: "Requested", ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		result = cloneReturn(created)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
func nullableUUID(id uuid.UUID) *uuid.UUID {
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func (s *postgresReturnsService) ApproveReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesReturn
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT status,reason,coalesce(original_invoice_id,'00000000-0000-0000-0000-000000000000'::uuid),coalesce(delivery_id,'00000000-0000-0000-0000-000000000000'::uuid),return_number FROM sales_returns WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`, id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrInvalidReturnTransition
		}
		r := &SalesReturn{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := rows.Scan(&r.Status, &r.Reason, &r.OriginalInvoiceID, &r.DeliveryID, &r.ReturnNumber); err != nil {
			return err
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if err := rApprove(r); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE sales_returns SET status='Approved',updated_at=now() WHERE id=$1`, id); err != nil {
			return err
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "sales_return", AggregateID: id,
				FromStatus: "Requested", ToStatus: "Approved", ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		result = cloneReturn(r)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
func rApprove(r *SalesReturn) error {
	if r.Status != "Requested" {
		return ErrInvalidReturnTransition
	}
	r.Status = "Approved"
	return nil
}

func (s *postgresReturnsService) InspectReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesReturn
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT status,reason,coalesce(original_invoice_id,'00000000-0000-0000-0000-000000000000'::uuid),coalesce(delivery_id,'00000000-0000-0000-0000-000000000000'::uuid),return_number FROM sales_returns WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`, id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrInvalidReturnTransition
		}
		r := &SalesReturn{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := rows.Scan(&r.Status, &r.Reason, &r.OriginalInvoiceID, &r.DeliveryID, &r.ReturnNumber); err != nil {
			return err
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if r.Status != "Approved" {
			return ErrInvalidReturnTransition
		}
		lineRows, err := tx.Query(ctx, `
			SELECT invoice_line_id,order_line_id,quantity,unit_price,discount,tax_rate
			FROM sales_return_lines WHERE return_id=$1 ORDER BY id`, id)
		if err != nil {
			return err
		}
		eventLines := make([]map[string]string, 0)
		for lineRows.Next() {
			var invoiceLineID, orderLineID *uuid.UUID
			var quantity, unitPrice, discount, taxRate decimal.Decimal
			if err := lineRows.Scan(&invoiceLineID, &orderLineID, &quantity, &unitPrice, &discount, &taxRate); err != nil {
				lineRows.Close()
				return err
			}
			line := map[string]string{
				"quantity": quantity.String(), "unit_price": unitPrice.String(),
				"discount": discount.String(), "tax_rate": taxRate.String(),
			}
			if invoiceLineID != nil {
				line["invoice_line_id"] = invoiceLineID.String()
			}
			if orderLineID != nil {
				line["order_line_id"] = orderLineID.String()
			}
			eventLines = append(eventLines, line)
		}
		if err := lineRows.Err(); err != nil {
			lineRows.Close()
			return err
		}
		lineRows.Close()
		r.Status = "Inspected"
		if _, err := tx.Exec(ctx, `UPDATE sales_returns SET status='Inspected',inspected_at=now(),updated_at=now() WHERE id=$1`, id); err != nil {
			return err
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "sales_return", AggregateID: id,
				FromStatus: "Approved", ToStatus: "Inspected", ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		if s.bus != nil {
			if err := s.bus.PublishWithinTx(ctx, tx, eventbus.Event{Type: "ReturnApproved", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: id, Payload: map[string]any{
				"return_id": id, "return_number": r.ReturnNumber, "original_invoice_id": r.OriginalInvoiceID,
				"delivery_id": r.DeliveryID, "lines": eventLines,
				"actor_id": auth.UserID, "correlation_id": auth.CorrelationID,
			}}); err != nil {
				return err
			}
		}
		result = cloneReturn(r)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
func (s *postgresReturnsService) CompleteReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error) {
	return s.transitionReturn(ctx, id, "Inspected", "Completed")
}

func (s *postgresReturnsService) RejectReturn(ctx context.Context, id uuid.UUID) (*SalesReturn, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesReturn
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT status,reason,coalesce(original_invoice_id,'00000000-0000-0000-0000-000000000000'::uuid),
			       coalesce(delivery_id,'00000000-0000-0000-0000-000000000000'::uuid),return_number
			FROM sales_returns WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
			id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrInvalidReturnTransition
		}
		r := &SalesReturn{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := rows.Scan(&r.Status, &r.Reason, &r.OriginalInvoiceID, &r.DeliveryID, &r.ReturnNumber); err != nil {
			return err
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		before := r.Status
		if before != "Requested" && before != "Approved" && before != "Inspected" {
			return ErrInvalidReturnTransition
		}
		r.Status = "Rejected"
		if _, err := tx.Exec(ctx, `UPDATE sales_returns SET status='Rejected',updated_at=now() WHERE id=$1`, id); err != nil {
			return err
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "sales_return", AggregateID: id,
				FromStatus: before, ToStatus: "Rejected", ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		result = cloneReturn(r)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *postgresReturnsService) transitionReturn(ctx context.Context, id uuid.UUID, from, to string) (*SalesReturn, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesReturn
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE sales_returns SET status=$1,updated_at=now()
			WHERE id=$2 AND tenant_id=$3 AND company_id=$4 AND status=$5`,
			to, id, auth.TenantID, auth.CompanyID, from)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrInvalidReturnTransition
		}
		result = &SalesReturn{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID, Status: to}
		if s.audit != nil {
			return s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "sales_return", AggregateID: id,
				FromStatus: from, ToStatus: to, ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *postgresReturnsService) ListReturns(ctx context.Context, status string, page, pageSize int) ([]*SalesReturn, int, error) {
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
	items := make([]*SalesReturn, 0)
	var total int
	offset := (page - 1) * pageSize
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		where := "tenant_id=$1 AND company_id=$2"
		args := []any{auth.TenantID, auth.CompanyID}
		if status != "" {
			where += " AND status=$3"
			args = append(args, status)
		}
		countRows, err := tx.Query(ctx, "SELECT count(*) FROM sales_returns WHERE "+where, args...)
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
		rows, err := tx.Query(ctx, `SELECT id,tenant_id,company_id,status,reason,coalesce(original_invoice_id,'00000000-0000-0000-0000-000000000000'::uuid),coalesce(delivery_id,'00000000-0000-0000-0000-000000000000'::uuid),return_number FROM sales_returns WHERE `+where+` ORDER BY created_at DESC,id LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2), listArgs...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			r := &SalesReturn{}
			if err := rows.Scan(&r.ID, &r.TenantID, &r.CompanyID, &r.Status, &r.Reason, &r.OriginalInvoiceID, &r.DeliveryID, &r.ReturnNumber); err != nil {
				return err
			}
			items = append(items, r)
		}
		return rows.Err()
	})
	return items, total, err
}
func (s *postgresReturnsService) GetReturnSummary(ctx context.Context, id uuid.UUID) (*SalesReturn, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var result *SalesReturn
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `SELECT status,reason,coalesce(original_invoice_id,'00000000-0000-0000-0000-000000000000'::uuid),coalesce(delivery_id,'00000000-0000-0000-0000-000000000000'::uuid),return_number FROM sales_returns WHERE id=$1 AND tenant_id=$2 AND company_id=$3`, id, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrInvalidReturnTransition
		}
		r := &SalesReturn{ID: id, TenantID: auth.TenantID, CompanyID: auth.CompanyID}
		if err := rows.Scan(&r.Status, &r.Reason, &r.OriginalInvoiceID, &r.DeliveryID, &r.ReturnNumber); err != nil {
			return err
		}
		result = cloneReturn(r)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
