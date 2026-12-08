package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	fulfillmentapplication "github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type Delivery = domain.Delivery
type DeliveryLine = domain.DeliveryLine

var (
	ErrOrderNotConfirmed      = domain.ErrOrderNotConfirmed
	ErrOverDeliveryNotAllowed = domain.ErrOverDeliveryNotAllowed
)

type postgresFulfillmentService struct {
	uow   db.UnitOfWork
	bus   eventbus.EventBus
	audit audit.AuditRecorder
}

func NewService(uow db.UnitOfWork, bus eventbus.EventBus, recorder audit.AuditRecorder) *postgresFulfillmentService {
	return &postgresFulfillmentService{uow: uow, bus: bus, audit: recorder}
}

func cloneDelivery(d *Delivery) *Delivery {
	copy := *d
	copy.Lines = append([]DeliveryLine(nil), d.Lines...)
	return &copy
}

func buildDeliveryCommercialPayload(ctx context.Context, tx db.Tx, delivery *Delivery) (map[string]any, error) {
	rows, err := tx.Query(ctx, `
		SELECT c.customer_ref,so.currency,dl.id,p.item_ref,p.name,uom.code,
		       sol.unit_price,sol.line_discount_pct,sol.tax_rate,COALESCE(sol.tax_code,'')
		FROM delivery_lines dl
		JOIN sales_orders so ON so.id=$1 AND so.tenant_id=$2 AND so.company_id=$3
		JOIN customers c ON c.id=so.customer_id
		JOIN sales_order_lines sol ON sol.id=dl.order_line_id
		JOIN products p ON p.id=sol.product_id
		JOIN units_of_measure uom ON uom.id=sol.uom_id
		WHERE dl.delivery_id=$4
		ORDER BY dl.id`,
		delivery.OrderID, delivery.TenantID, delivery.CompanyID, delivery.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lines := make([]map[string]string, 0, len(delivery.Lines))
	taxes := make([]map[string]string, 0)
	discounts := make([]map[string]string, 0)
	subtotal, discountTotal, taxTotal := decimal.Zero, decimal.Zero, decimal.Zero
	var customerRef, currency string
	for rows.Next() {
		var lineID uuid.UUID
		var itemRef, description, unit, taxCode string
		var unitPrice, discountPct, taxRate decimal.Decimal
		if err := rows.Scan(&customerRef, &currency, &lineID, &itemRef, &description, &unit,
			&unitPrice, &discountPct, &taxRate, &taxCode); err != nil {
			return nil, err
		}
		if itemRef == "" {
			return nil, fmt.Errorf("delivery line %s is missing product item_ref", lineID)
		}
		if unit == "" {
			return nil, fmt.Errorf("delivery line %s is missing unit code", lineID)
		}
		var quantity decimal.Decimal
		for _, deliveryLine := range delivery.Lines {
			if deliveryLine.ID == lineID {
				quantity = deliveryLine.Quantity
				break
			}
		}
		if quantity.IsZero() {
			continue
		}
		base := quantity.Mul(unitPrice).Round(4)
		discount := base.Mul(discountPct).Div(decimal.NewFromInt(100)).Round(4)
		netAmount := base.Sub(discount)
		tax := netAmount.Mul(taxRate).Div(decimal.NewFromInt(100)).Round(4)
		subtotal = subtotal.Add(base)
		discountTotal = discountTotal.Add(discount)
		taxTotal = taxTotal.Add(tax)
		lines = append(lines, map[string]string{
			"line_id": lineID.String(), "item_ref": itemRef, "description": description,
			"quantity": quantity.String(), "unit": unit, "unit_price": unitPrice.String(),
			"net_amount": netAmount.String(),
		})
		if !tax.IsZero() || !taxRate.IsZero() {
			if taxCode == "" {
				return nil, fmt.Errorf("delivery line %s is missing tax_code", lineID)
			}
			taxes = append(taxes, map[string]string{"tax_code": taxCode, "rate": taxRate.Div(decimal.NewFromInt(100)).String(), "amount": tax.String()})
		}
		if !discount.IsZero() {
			discounts = append(discounts, map[string]string{"line_id": lineID.String(), "amount": discount.String()})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 || customerRef == "" || currency == "" {
		return nil, fmt.Errorf("delivery commercial payload requires customer, currency, and lines")
	}
	total := subtotal.Sub(discountTotal).Add(taxTotal)
	return map[string]any{
		"delivery_id": delivery.ID.String(), "order_id": delivery.OrderID.String(),
		"document_id": delivery.DeliveryNumber, "customer_ref": customerRef, "currency": currency,
		"lines": lines, "taxes": taxes, "discounts": discounts,
		"subtotal": subtotal.String(), "discount": discountTotal.String(),
		"tax": taxTotal.String(), "total": total.String(),
		"tenant_id": delivery.TenantID.String(), "company_id": delivery.CompanyID.String(),
		"order_line_updates": func() []map[string]any {
			updates := make([]map[string]any, 0, len(delivery.Lines))
			for _, line := range delivery.Lines {
				updates = append(updates, map[string]any{
					"delivery_line_id": line.ID.String(),
					"order_line_id":    line.OrderLineID.String(),
					"quantity":         line.Quantity.String(),
				})
			}
			return updates
		}(),
	}, nil
}

func (s *postgresFulfillmentService) RecordDelivery(ctx context.Context, cmd fulfillmentapplication.RecordDeliveryCommand) (*Delivery, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	orderID, delivery := cmd.OrderID, cmd.Delivery
	if delivery == nil {
		return nil, ErrOverDeliveryNotAllowed
	}
	if delivery.ID == uuid.Nil {
		delivery.ID = uuid.New()
	}
	var result *Delivery
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT order_status FROM sales_orders
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
			orderID, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		if !rows.Next() {
			return ErrOrderNotConfirmed
		}
		var confirmedStatus string
		if err := rows.Scan(&confirmedStatus); err != nil {
			return err
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if confirmedStatus != "Confirmed" {
			return ErrOrderNotConfirmed
		}
		ordered := make(map[uuid.UUID]decimal.Decimal)
		delivered := make(map[uuid.UUID]decimal.Decimal)
		lineRows, err := tx.Query(ctx, `
			SELECT id,ordered_quantity,delivered_quantity
			FROM sales_order_lines
			WHERE order_id=$1
			FOR UPDATE`, orderID)
		if err != nil {
			return err
		}
		for lineRows.Next() {
			var lineID uuid.UUID
			var orderedQuantity, deliveredQuantity decimal.Decimal
			if err := lineRows.Scan(&lineID, &orderedQuantity, &deliveredQuantity); err != nil {
				lineRows.Close()
				return err
			}
			ordered[lineID] = orderedQuantity
			delivered[lineID] = deliveredQuantity
		}
		if err := lineRows.Err(); err != nil {
			lineRows.Close()
			return err
		}
		lineRows.Close()
		if len(ordered) == 0 {
			return ErrOverDeliveryNotAllowed
		}
		created, err := NewDeliveryTransaction(delivery, orderID, auth, tx, ctx)
		if err != nil {
			return err
		}
		for _, line := range created.Lines {
			if line.Quantity.LessThanOrEqual(decimal.Zero) ||
				line.Quantity.GreaterThan(ordered[line.OrderLineID].Sub(delivered[line.OrderLineID])) {
				return ErrOverDeliveryNotAllowed
			}
			tag, err := tx.Exec(ctx, `
				UPDATE sales_order_lines
				SET delivered_quantity=delivered_quantity+$2
				WHERE id=$1 AND order_id=$3
				  AND delivered_quantity+$2 <= ordered_quantity`,
				line.OrderLineID, line.Quantity, orderID)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return ErrOverDeliveryNotAllowed
			}
			delivered[line.OrderLineID] = delivered[line.OrderLineID].Add(line.Quantity)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO deliveries(id,tenant_id,company_id,order_id,delivery_number,status,delivered_at)
			VALUES ($1,$2,$3,$4,$5,'Recorded',now())`,
			created.ID, auth.TenantID, auth.CompanyID, orderID, created.DeliveryNumber); err != nil {
			return err
		}
		for _, line := range created.Lines {
			if _, err := tx.Exec(ctx, `
				INSERT INTO delivery_lines(id,delivery_id,order_line_id,quantity)
				VALUES ($1,$2,$3,$4)`, line.ID, created.ID, line.OrderLineID, line.Quantity); err != nil {
				return err
			}
		}
		hasRemaining := false
		for lineID, orderedQuantity := range ordered {
			if delivered[lineID].LessThan(orderedQuantity) {
				hasRemaining = true
				break
			}
		}
		fulfillmentStatus := "Partial"
		if !hasRemaining {
			fulfillmentStatus = "Completed"
		}
		if s.audit != nil {
			if err := s.audit.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateType: "delivery", AggregateID: created.ID,
				FromStatus: "None", ToStatus: "Recorded", ActorID: auth.UserID, CorrelationID: auth.CorrelationID,
			}); err != nil {
				return err
			}
		}
		if s.bus != nil {
			payload, err := buildDeliveryCommercialPayload(ctx, tx, created)
			if err != nil {
				return err
			}
			events := []eventbus.Event{
				{Type: "DeliveryRecorded", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: created.ID, Payload: map[string]any{"order_id": orderID, "delivery_id": created.ID, "fulfillment_status": fulfillmentStatus}},
				{Type: "DeliveryCompleted", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: created.ID, Payload: payload},
			}
			if !hasRemaining {
				events = append(events, eventbus.Event{Type: "OrderFulfillmentCompleted", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: orderID, Payload: map[string]any{"order_id": orderID}})
			}
			if err := s.bus.PublishWithinTx(ctx, tx, events...); err != nil {
				return err
			}
		}
		result = cloneDelivery(created)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func NewDeliveryTransaction(delivery *Delivery, orderID uuid.UUID, auth security.AuthContext, tx db.Tx, ctx context.Context) (*Delivery, error) {
	if delivery.DeliveryNumber == "" || len(delivery.Lines) == 0 {
		return nil, ErrOverDeliveryNotAllowed
	}
	lines := append([]DeliveryLine(nil), delivery.Lines...)
	for i := range lines {
		line := &lines[i]
		if line.ID == uuid.Nil {
			line.ID = uuid.New()
		}
		if line.Quantity.LessThanOrEqual(decimal.Zero) {
			return nil, ErrOverDeliveryNotAllowed
		}
	}
	return &Delivery{ID: delivery.ID, TenantID: auth.TenantID, CompanyID: auth.CompanyID, OrderID: orderID,
		DeliveryNumber: delivery.DeliveryNumber, Status: "Recorded", Lines: lines}, nil
}

func (s *postgresFulfillmentService) GetDeliveredSummary(ctx context.Context, orderID uuid.UUID) (map[uuid.UUID]decimal.Decimal, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	out := make(map[uuid.UUID]decimal.Decimal)
	err := s.uow.WithinTx(ctx, func(tx db.Tx) error {
		rows, err := tx.Query(ctx, `
			SELECT sol.id,sol.delivered_quantity
			FROM sales_order_lines sol
			JOIN sales_orders so ON so.id=sol.order_id
			WHERE sol.order_id=$1 AND so.tenant_id=$2 AND so.company_id=$3`,
			orderID, auth.TenantID, auth.CompanyID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			var qty decimal.Decimal
			if err := rows.Scan(&id, &qty); err != nil {
				return err
			}
			out[id] = qty
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("get delivered summary: %w", err)
	}
	return out, nil
}
