package orders

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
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
			_, err = tx.Exec(ctx, `
				UPDATE sales_orders SET fulfillment_status='Partial',version=version+1,updated_at=now()
				WHERE id=$1 AND order_status='Confirmed' AND fulfillment_status<>'Completed'`, orderID)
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
			invoiceID, err := eventUUID(event, "invoice_id")
			if err != nil {
				return err
			}
			_, err = tx.Exec(ctx, `
				UPDATE sales_orders so
				SET payment_status=(
					SELECT CASE
						WHEN coalesce(sum(pa.allocated_amount),0)>=coalesce(sum(si.total),0) THEN 'Paid'
						WHEN coalesce(sum(pa.allocated_amount),0)>0 THEN 'Partial'
						ELSE 'Unpaid'
					END
					FROM sales_invoices si
					LEFT JOIN payment_allocations pa ON pa.invoice_id=si.id
					WHERE si.order_id=so.id AND si.commercial_status='COMMERCIAL_POSTED'
				),
				version=version+1,updated_at=now()
				WHERE so.id=(SELECT order_id FROM sales_invoices WHERE id=$1)`, invoiceID)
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
