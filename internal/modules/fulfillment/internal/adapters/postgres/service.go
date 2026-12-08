package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	fulfillmentapplication "github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/application"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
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
	uow         db.UnitOfWork
	bus         eventbus.EventBus
	audit       audit.AuditRecorder
	orderReader orders.OrderReader
}

func NewService(uow db.UnitOfWork, bus eventbus.EventBus, recorder audit.AuditRecorder, readers ...any) *postgresFulfillmentService {
	service := &postgresFulfillmentService{uow: uow, bus: bus, audit: recorder, orderReader: orders.NewPostgresOrderReader()}
	for _, reader := range readers {
		switch typed := reader.(type) {
		case orders.OrderReader:
			service.orderReader = typed
		}
	}
	return service
}

func cloneDelivery(d *Delivery) *Delivery {
	copy := *d
	copy.Lines = append([]DeliveryLine(nil), d.Lines...)
	return &copy
}

func buildDeliveryCommercialPayload(ctx context.Context, tx db.Tx, delivery *Delivery, orderReader orders.OrderReader) (map[string]any, error) {
	if orderReader == nil {
		return nil, fmt.Errorf("order reader is required")
	}
	order, err := orderReader.GetOrderSnapshotTx(ctx, tx, delivery.TenantID, delivery.CompanyID, delivery.OrderID)
	if err != nil {
		return nil, err
	}
	orderLines := make(map[uuid.UUID]orders.OrderLine, len(order.Lines))
	for _, line := range order.Lines {
		orderLines[line.ID] = line
	}
	lines := make([]map[string]string, 0, len(delivery.Lines))
	taxes := make([]map[string]string, 0)
	discounts := make([]map[string]string, 0)
	subtotal, discountTotal, taxTotal := decimal.Zero, decimal.Zero, decimal.Zero
	for _, deliveryLine := range delivery.Lines {
		orderLine, ok := orderLines[deliveryLine.OrderLineID]
		if !ok {
			return nil, fmt.Errorf("delivery line %s references a missing order line", deliveryLine.ID)
		}
		if orderLine.ItemRef == "" || orderLine.UOMCode == "" {
			return nil, fmt.Errorf("delivery line %s is missing catalog data", deliveryLine.ID)
		}
		quantity := deliveryLine.Quantity
		if quantity.IsZero() {
			continue
		}
		base := quantity.Mul(orderLine.UnitPrice).Round(4)
		discount := base.Mul(orderLine.LineDiscountPct).Div(decimal.NewFromInt(100)).Round(4)
		netAmount := base.Sub(discount)
		tax := netAmount.Mul(orderLine.TaxRate).Div(decimal.NewFromInt(100)).Round(4)
		subtotal = subtotal.Add(base)
		discountTotal = discountTotal.Add(discount)
		taxTotal = taxTotal.Add(tax)
		lines = append(lines, map[string]string{
			"line_id": deliveryLine.ID.String(), "item_ref": orderLine.ItemRef, "description": orderLine.ProductName,
			"quantity": quantity.String(), "unit": orderLine.UOMCode, "unit_price": orderLine.UnitPrice.String(),
			"net_amount": netAmount.String(),
		})
		if !tax.IsZero() || !orderLine.TaxRate.IsZero() {
			taxCode := orderLine.TaxCode
			if taxCode == "" {
				return nil, fmt.Errorf("delivery line %s is missing tax_code", deliveryLine.ID)
			}
			taxes = append(taxes, map[string]string{"tax_code": taxCode, "rate": orderLine.TaxRate.Div(decimal.NewFromInt(100)).String(), "amount": tax.String()})
		}
		if !discount.IsZero() {
			discounts = append(discounts, map[string]string{"line_id": deliveryLine.ID.String(), "amount": discount.String()})
		}
	}
	if len(lines) == 0 || order.CustomerRef == "" || order.Currency == "" {
		return nil, fmt.Errorf("delivery commercial payload requires customer, currency, and lines")
	}
	total := subtotal.Sub(discountTotal).Add(taxTotal)
	return map[string]any{
		"delivery_id": delivery.ID.String(), "order_id": delivery.OrderID.String(),
		"document_id": delivery.DeliveryNumber, "customer_ref": order.CustomerRef, "currency": order.Currency,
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
		if s.orderReader == nil {
			return fmt.Errorf("order reader is required")
		}
		order, err := s.orderReader.GetOrderSnapshotTx(ctx, tx, auth.TenantID, auth.CompanyID, orderID)
		if err != nil {
			return err
		}
		if order.OrderStatus != "Confirmed" {
			return ErrOrderNotConfirmed
		}
		ordered := make(map[uuid.UUID]decimal.Decimal)
		delivered := make(map[uuid.UUID]decimal.Decimal)
		for _, line := range order.Lines {
			ordered[line.ID] = line.OrderedQuantity
			delivered[line.ID] = line.DeliveredQuantity
		}
		if len(ordered) == 0 {
			return ErrOverDeliveryNotAllowed
		}
		created, err := NewDeliveryTransaction(delivery, orderID, auth, tx, ctx)
		if err != nil {
			return err
		}
		updates := make(map[uuid.UUID]decimal.Decimal, len(created.Lines))
		for _, line := range created.Lines {
			if line.Quantity.LessThanOrEqual(decimal.Zero) ||
				line.Quantity.GreaterThan(ordered[line.OrderLineID].Sub(delivered[line.OrderLineID])) {
				return ErrOverDeliveryNotAllowed
			}
			updates[line.OrderLineID] = updates[line.OrderLineID].Add(line.Quantity)
			delivered[line.OrderLineID] = delivered[line.OrderLineID].Add(line.Quantity)
		}
		if err := s.orderReader.AddDeliveredQuantitiesTx(ctx, tx, auth.TenantID, auth.CompanyID, orderID, updates); err != nil {
			return ErrOverDeliveryNotAllowed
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
			payload, err := buildDeliveryCommercialPayload(ctx, tx, created, s.orderReader)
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
		if s.orderReader == nil {
			return fmt.Errorf("order reader is required")
		}
		order, err := s.orderReader.GetOrderSnapshotTx(ctx, tx, auth.TenantID, auth.CompanyID, orderID)
		if err != nil {
			return err
		}
		for _, line := range order.Lines {
			out[line.ID] = line.DeliveredQuantity
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("get delivered summary: %w", err)
	}
	return out, nil
}
