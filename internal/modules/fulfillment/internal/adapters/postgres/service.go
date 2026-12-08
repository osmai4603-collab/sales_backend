package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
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

func (s *postgresFulfillmentService) RecordDelivery(ctx context.Context, orderID uuid.UUID, orderStatus string, delivery *Delivery, ordered, delivered map[uuid.UUID]decimal.Decimal) (*Delivery, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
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
		created, err := NewDeliveryTransaction(delivery, orderID, auth, tx, ctx)
		if err != nil {
			return err
		}
		for _, line := range created.Lines {
			lineRows, err := tx.Query(ctx, `
				SELECT ordered_quantity,delivered_quantity FROM sales_order_lines
				WHERE id=$1 AND order_id=$2 FOR UPDATE`, line.OrderLineID, orderID)
			if err != nil {
				return err
			}
			if !lineRows.Next() {
				lineRows.Close()
				return ErrOverDeliveryNotAllowed
			}
			var orderedQty, deliveredQty decimal.Decimal
			if err := lineRows.Scan(&orderedQty, &deliveredQty); err != nil {
				lineRows.Close()
				return err
			}
			lineRows.Close()
			if line.Quantity.LessThanOrEqual(decimal.Zero) || line.Quantity.GreaterThan(orderedQty.Sub(deliveredQty)) {
				return ErrOverDeliveryNotAllowed
			}
			if _, err := tx.Exec(ctx, `UPDATE sales_order_lines SET delivered_quantity=delivered_quantity+$1 WHERE id=$2`, line.Quantity, line.OrderLineID); err != nil {
				return err
			}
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
		statusRows, err := tx.Query(ctx, `
			SELECT count(*) FILTER (WHERE delivered_quantity < ordered_quantity),
			       count(*) FROM sales_order_lines WHERE order_id=$1`, orderID)
		if err != nil {
			return err
		}
		defer statusRows.Close()
		var remaining, allCount int
		if statusRows.Next() {
			if err := statusRows.Scan(&remaining, &allCount); err != nil {
				return err
			}
		}
		if err := statusRows.Err(); err != nil {
			statusRows.Close()
			return err
		}
		statusRows.Close()
		fulfillmentStatus := "Partial"
		if remaining == 0 {
			fulfillmentStatus = "Completed"
		}
		if _, err := tx.Exec(ctx, `UPDATE sales_orders SET fulfillment_status=$1,version=version+1,updated_at=now() WHERE id=$2`, fulfillmentStatus, orderID); err != nil {
			return err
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
			payload, err := buildDeliveryWirePayload(ctx, tx, created)
			if err != nil {
				return err
			}
			events := []eventbus.Event{
				{Type: "DeliveryRecorded", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: created.ID, Payload: map[string]any{"order_id": orderID, "delivery_id": created.ID, "fulfillment_status": fulfillmentStatus}},
				{Type: "DeliveryCompleted", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: created.ID, Payload: payload},
			}
			if remaining == 0 {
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

func buildDeliveryWirePayload(ctx context.Context, tx db.Tx, delivery *Delivery) (map[string]any, error) {
	rows, err := tx.Query(ctx, `
		SELECT customers.customer_ref,deliveries.delivery_number,sales_orders.order_number,sales_orders.currency,
		       delivery_lines.id,products.item_ref,products.name,delivery_lines.quantity,units_of_measure.code,
		       sales_order_lines.unit_price,sales_order_lines.line_discount_pct,sales_order_lines.tax_rate,
		       COALESCE(sales_order_lines.tax_code,'')
		FROM deliveries
		JOIN sales_orders ON sales_orders.id=deliveries.order_id
		JOIN customers ON customers.id=sales_orders.customer_id
		JOIN delivery_lines ON delivery_lines.delivery_id=deliveries.id
		JOIN sales_order_lines ON sales_order_lines.id=delivery_lines.order_line_id
		JOIN products ON products.id=sales_order_lines.product_id
		JOIN units_of_measure ON units_of_measure.id=sales_order_lines.uom_id
		WHERE deliveries.id=$1 AND deliveries.tenant_id=$2 AND deliveries.company_id=$3
		ORDER BY delivery_lines.id`,
		delivery.ID, delivery.TenantID, delivery.CompanyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := make([]map[string]string, 0)
	taxes := make([]map[string]string, 0)
	discounts := make([]map[string]string, 0)
	var customerRef, deliveryNumber, orderNumber, currency string
	subtotal, discountTotal, taxTotal := decimal.Zero, decimal.Zero, decimal.Zero
	for rows.Next() {
		var lineID uuid.UUID
		var itemRef, description, unit, taxCode string
		var quantity, unitPrice, discountPct, taxRate decimal.Decimal
		if err := rows.Scan(&customerRef, &deliveryNumber, &orderNumber, &currency, &lineID,
			&itemRef, &description, &quantity, &unit, &unitPrice, &discountPct, &taxRate, &taxCode); err != nil {
			return nil, err
		}
		base := quantity.Mul(unitPrice).Round(4)
		discount := base.Mul(discountPct).Div(decimal.NewFromInt(100)).Round(4)
		netAmount := base.Sub(discount)
		tax := netAmount.Mul(taxRate).Div(decimal.NewFromInt(100)).Round(4)
		if (!tax.IsZero() || !taxRate.IsZero()) && taxCode == "" {
			return nil, fmt.Errorf("delivery line %s is missing tax_code", lineID)
		}
		subtotal = subtotal.Add(base)
		discountTotal = discountTotal.Add(discount)
		taxTotal = taxTotal.Add(tax)
		lines = append(lines, map[string]string{
			"line_id": lineID.String(), "item_ref": itemRef, "description": description,
			"quantity": quantity.String(), "unit": unit, "unit_price": unitPrice.String(),
			"net_amount": base.String(),
		})
		if !tax.IsZero() || !taxRate.IsZero() {
			taxes = append(taxes, map[string]string{
				"tax_code": taxCode, "rate": taxRate.Div(decimal.NewFromInt(100)).String(), "amount": tax.String(),
			})
		}
		if !discount.IsZero() {
			discounts = append(discounts, map[string]string{"line_id": lineID.String(), "amount": discount.String()})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 || customerRef == "" || deliveryNumber == "" || currency == "" {
		return nil, fmt.Errorf("delivery wire payload requires customer, document, currency, and lines")
	}
	total := subtotal.Sub(discountTotal).Add(taxTotal)
	return map[string]any{
		"delivery_id": delivery.ID.String(), "order_id": delivery.OrderID.String(),
		"document_id": deliveryNumber, "customer_ref": customerRef, "currency": currency,
		"lines": lines, "taxes": taxes, "discounts": discounts,
		"subtotal": subtotal.String(), "discount": discountTotal.String(),
		"tax": taxTotal.String(), "total": total.String(),
	}, nil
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
