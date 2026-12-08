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
			events := []eventbus.Event{
				{Type: "DeliveryRecorded", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: created.ID, Payload: map[string]any{"order_id": orderID, "delivery_id": created.ID, "fulfillment_status": fulfillmentStatus}},
				{Type: "DeliveryCompleted", TenantID: auth.TenantID, CompanyID: auth.CompanyID, AggregateID: created.ID, Payload: map[string]any{"order_id": orderID, "delivery_id": created.ID}},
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

func NewDeliveryTransaction(delivery *Delivery, orderID uuid.UUID, auth security.AuthContext, tx db.Tx, ctx context.Context) (*Delivery, error) {
	if delivery.DeliveryNumber == "" || len(delivery.Lines) == 0 {
		return nil, ErrOverDeliveryNotAllowed
	}
	for _, line := range delivery.Lines {
		if line.Quantity.LessThanOrEqual(decimal.Zero) {
			return nil, ErrOverDeliveryNotAllowed
		}
	}
	return &Delivery{ID: delivery.ID, TenantID: auth.TenantID, CompanyID: auth.CompanyID, OrderID: orderID,
		DeliveryNumber: delivery.DeliveryNumber, Status: "Recorded", Lines: append([]DeliveryLine(nil), delivery.Lines...)}, nil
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
