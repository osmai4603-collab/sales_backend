package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

func RegisterEventListeners(registrar eventbus.HandlerRegistrar) error {
	if registrar == nil {
		return errors.New("event handler registrar is required")
	}
	handlers := map[string]eventbus.Handler{
		"DeliveryRecorded": func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
			orderID, err := eventUUID(event, "order_id")
			if err != nil {
				return err
			}
			if err := applyOrderLineUpdates(ctx, tx, event, "delivered_quantity"); err != nil {
				return err
			}
			status, _ := eventPayloadString(event, "fulfillment_status")
			if status == "" {
				status = "Partial"
			}
			_, err = tx.Exec(ctx, `
				UPDATE sales_orders SET fulfillment_status=$2,version=version+1,updated_at=now()
				WHERE id=$1 AND order_status='Confirmed'`, orderID, status)
			return err
		},
		"OrderFulfillmentCompleted": func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
			orderID, err := eventUUID(event, "order_id")
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `
				UPDATE sales_orders SET fulfillment_status='Completed',version=version+1,updated_at=now()
				WHERE id=$1 AND order_status='Confirmed'`, orderID)
			return err
		},
		"InvoiceCommercialPosted": func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
			orderID, err := eventUUID(event, "order_id")
			if err != nil {
				return err
			}
			if err := applyOrderLineUpdates(ctx, tx, event, "invoiced_quantity"); err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `
				UPDATE sales_orders so
				SET invoicing_status=CASE
					WHEN NOT EXISTS (
						SELECT 1 FROM sales_order_lines sol
						WHERE sol.order_id=so.id
						  AND sol.invoiced_quantity < CASE so.invoicing_policy
							WHEN 'DELIVERED' THEN sol.delivered_quantity
							ELSE sol.ordered_quantity END
					) THEN 'Fully Invoiced'
					WHEN EXISTS (SELECT 1 FROM sales_order_lines sol WHERE sol.order_id=so.id AND sol.invoiced_quantity>0)
						THEN 'Partial'
					ELSE 'Not Invoiced'
				END,
				version=version+1,updated_at=now()
				WHERE so.id=$1`, orderID)
			return err
		},
		"CustomerPaymentRecorded": func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
			orderID, err := eventUUID(event, "order_id")
			if err != nil {
				return err
			}
			status, _ := eventPayloadString(event, "payment_status")
			if status != "Paid" && status != "Partial" {
				status = "Unpaid"
			}
			_, err = tx.Exec(ctx, `
				UPDATE sales_orders SET payment_status=$2,version=version+1,updated_at=now()
				WHERE id=$1 AND tenant_id=$3 AND company_id=$4`,
				orderID, status, event.TenantID, event.CompanyID)
			return err
		},
	}
	for eventType, handler := range handlers {
		if err := registrar.RegisterHandler(eventType, handler); err != nil {
			return fmt.Errorf("register %s listener: %w", eventType, err)
		}
	}
	return nil
}

func eventUUID(event eventbus.Event, key string) (uuid.UUID, error) {
	payload, ok := event.Payload.(map[string]any)
	if !ok {
		return uuid.Nil, fmt.Errorf("event %q payload must be an object", event.Type)
	}
	id, ok := payload[key].(uuid.UUID)
	if !ok || id == uuid.Nil {
		return uuid.Nil, fmt.Errorf("event %q requires UUID %q", event.Type, key)
	}
	return id, nil
}

func eventPayloadString(event eventbus.Event, key string) (string, bool) {
	payload, ok := event.Payload.(map[string]any)
	if !ok {
		return "", false
	}
	value, ok := payload[key].(string)
	return value, ok
}

func applyOrderLineUpdates(ctx context.Context, tx db.Tx, event eventbus.Event, column string) error {
	payload, ok := event.Payload.(map[string]any)
	if !ok {
		return fmt.Errorf("event %q payload must be an object", event.Type)
	}
	raw, ok := payload["order_line_updates"]
	if !ok {
		return nil
	}

	var updates []map[string]string
	switch typed := raw.(type) {
	case []map[string]string:
		updates = typed
	case []any:
		for _, item := range typed {
			if update, ok := item.(map[string]any); ok {
				lineID, lineIDOK := update["order_line_id"].(string)
				quantity, quantityOK := update["quantity"].(string)
				if lineIDOK && quantityOK {
					updates = append(updates, map[string]string{"order_line_id": lineID, "quantity": quantity})
				}
			}
		}
	default:
		return fmt.Errorf("event %q has invalid order_line_updates", event.Type)
	}

	for _, update := range updates {
		lineID, err := uuid.Parse(update["order_line_id"])
		if err != nil {
			return fmt.Errorf("event %q has invalid order line id: %w", event.Type, err)
		}
		quantity, err := decimal.NewFromString(update["quantity"])
		if err != nil {
			return fmt.Errorf("event %q has invalid line quantity: %w", event.Type, err)
		}
		var query string
		switch column {
		case "delivered_quantity":
			query = "UPDATE sales_order_lines SET delivered_quantity=delivered_quantity+$1 WHERE id=$2"
		case "invoiced_quantity":
			query = "UPDATE sales_order_lines SET invoiced_quantity=invoiced_quantity+$1 WHERE id=$2"
		default:
			return fmt.Errorf("unsupported order line update column %q", column)
		}
		if _, err := tx.Exec(ctx, query, quantity, lineID); err != nil {
			return err
		}
	}
	return nil
}
