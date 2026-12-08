package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment/internal/domain"
	accountingintegration "github.com/osmai4603-collab/sales_backend/internal/modules/integration"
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

func (s *postgresFulfillmentService) RecordDelivery(ctx context.Context, orderID uuid.UUID, args ...any) (*Delivery, error) {
	auth, ok := security.FromContext(ctx)
	if !ok {
		return nil, security.ErrUnauthorized
	}
	var delivery *Delivery
	var ordered, delivered map[uuid.UUID]decimal.Decimal
	if len(args) == 1 {
		delivery, _ = args[0].(*Delivery)
		ordered = make(map[uuid.UUID]decimal.Decimal)
		delivered = make(map[uuid.UUID]decimal.Decimal)
	} else if len(args) >= 4 {
		delivery, _ = args[1].(*Delivery)
		ordered, _ = args[2].(map[uuid.UUID]decimal.Decimal)
		delivered, _ = args[3].(map[uuid.UUID]decimal.Decimal)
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
			if line.Quantity.LessThanOrEqual(decimal.Zero) ||
				line.Quantity.GreaterThan(ordered[line.OrderLineID].Sub(delivered[line.OrderLineID])) {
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
			payload, err := accountingintegration.BuildDeliveryWirePayload(ctx, tx, created.TenantID, created.CompanyID, created.ID, created.OrderID)
			if err != nil {
				return err
			}
			lineUpdates := make([]map[string]string, 0, len(created.Lines))
			for _, line := range created.Lines {
				lineUpdates = append(lineUpdates, map[string]string{
					"order_line_id": line.OrderLineID.String(),
					"quantity":      line.Quantity.String(),
				})
			}
			payload["order_line_updates"] = lineUpdates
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
