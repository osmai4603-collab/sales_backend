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
			_, err = tx.Exec(ctx, updateOrderPaymentStatusSQL, invoiceID, event.TenantID, event.CompanyID)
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

const updateOrderPaymentStatusSQL = `
	WITH target_order AS (
		SELECT order_id
		FROM sales_invoices
		WHERE id=$1 AND tenant_id=$2 AND company_id=$3
	),
	allocation_totals AS (
		SELECT invoice_id,sum(allocated_amount) AS allocated_total
		FROM payment_allocations
		GROUP BY invoice_id
	),
	order_totals AS (
		SELECT si.order_id,
		       sum(si.total) AS invoice_total,
		       sum(coalesce(at.allocated_total,0)) AS allocated_total
		FROM sales_invoices si
		JOIN target_order target ON target.order_id=si.order_id
		LEFT JOIN allocation_totals at ON at.invoice_id=si.id
		WHERE si.tenant_id=$2 AND si.company_id=$3
		  AND si.commercial_status='COMMERCIAL_POSTED'
		GROUP BY si.order_id
	)
	UPDATE sales_orders so
	SET payment_status=CASE
			WHEN totals.invoice_total>0 AND totals.allocated_total>=totals.invoice_total THEN 'Paid'
			WHEN totals.allocated_total>0 THEN 'Partial'
			ELSE 'Unpaid'
		END,
		version=version+1,updated_at=now()
	FROM order_totals totals
	WHERE so.id=totals.order_id AND so.tenant_id=$2 AND so.company_id=$3`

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
