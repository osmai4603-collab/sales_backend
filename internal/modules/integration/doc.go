// Package integration provides the anti-corruption layer and outbound reconciliation.
package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/internal/acl"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/reconciler"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

type SourceEvent struct {
	EventID     uuid.UUID
	EventType   string
	TenantID    uuid.UUID
	CompanyID   uuid.UUID
	AggregateID uuid.UUID
	OccurredAt  time.Time
	EffectiveAt time.Time
	Payload     any
}

type InboundWireEvent = acl.InboundWireEvent

type OutboxEvent = reconciler.OutboxEvent

func MapOutboxEvent(event OutboxEvent) (InboundWireEvent, error) {
	return reconciler.MapOutboxEvent(event)
}

func ClassifyPublisherStatus(status int) string {
	return reconciler.ClassifyPublisherStatus(status)
}

func IsKnownAccountingStatus(status string) bool {
	return reconciler.IsKnownAccountingStatus(status)
}

var (
	ErrInvalidEvent = errors.New("invalid integration event")
)

func MapEvent(event SourceEvent) (InboundWireEvent, error) {
	if event.EventID == uuid.Nil {
		event.EventID = uuid.New()
	}
	if event.OccurredAt.IsZero() {
		return InboundWireEvent{}, fmt.Errorf("%w: occurred_at is required", ErrInvalidEvent)
	}
	if event.EffectiveAt.IsZero() {
		event.EffectiveAt = event.OccurredAt
	}
	return acl.MapEvent(acl.SourceEvent{
		EventID: event.EventID, EventType: event.EventType, TenantID: event.TenantID,
		CompanyID: event.CompanyID, AggregateID: event.AggregateID,
		OccurredAt: event.OccurredAt, EffectiveAt: event.EffectiveAt, Payload: event.Payload,
	})
}

type OutboxStore interface {
	EnqueueWithinTx(ctx context.Context, tx db.Tx, event InboundWireEvent) error
}

func NewOutboxStore() OutboxStore {
	return outboxStore{}
}

type outboxStore struct{}

func (outboxStore) EnqueueWithinTx(ctx context.Context, tx db.Tx, event InboundWireEvent) error {
	if event.EventType == "" || event.TenantID == "" || event.CompanyID == "" ||
		event.SourceEventID == "" || event.IdempotencyKey == "" || event.OrderingKey == "" {
		return fmt.Errorf("%w: required outbox fields are missing", ErrInvalidEvent)
	}
	payload, err := marshalPayload(event)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO integration_outbox
		    (source_event_id, event_type, schema_version, tenant_id, company_id,
		     idempotency_key, ordering_key, payload, status, attempt_count, next_attempt_at)
		VALUES ($1,$2,$3,$4::uuid,$5::uuid,$6,$7,$8::jsonb,'PENDING',0,NOW())
		ON CONFLICT (source_event_id) DO NOTHING`,
		event.SourceEventID, event.EventType, event.SchemaVersion, event.TenantID, event.CompanyID,
		event.IdempotencyKey, event.OrderingKey, payload,
	)
	if err != nil {
		return fmt.Errorf("enqueue integration outbox: %w", err)
	}
	return nil
}

func marshalPayload(event InboundWireEvent) ([]byte, error) {
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("marshal integration event: %w", err)
	}
	return payload, nil
}

// RegisterOutboxSubscriber makes integration responsible for deciding which
// internal domain events become accountant integration outbox events.
func RegisterOutboxSubscriber(registrar eventbus.HandlerRegistrar) error {
	store := NewOutboxStore()
	for _, eventType := range acl.EventTypes() {
		eventType := eventType
		if err := registrar.RegisterHandler(eventType, func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
			mapped, err := MapEvent(SourceEvent{
				EventID: event.EventID, EventType: event.Type, TenantID: event.TenantID,
				CompanyID: event.CompanyID, AggregateID: event.AggregateID,
				OccurredAt: time.Now().UTC(), EffectiveAt: time.Now().UTC(), Payload: event.Payload,
			})
			if err != nil {
				return err
			}
			return store.EnqueueWithinTx(ctx, tx, mapped)
		}); err != nil {
			return err
		}
	}
	return nil
}

func BuildDeliveryWirePayload(ctx context.Context, tx db.Tx, tenantID, companyID, deliveryID, orderID uuid.UUID) (map[string]any, error) {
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
		deliveryID, tenantID, companyID)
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
			taxes = append(taxes, map[string]string{"tax_code": taxCode, "rate": taxRate.Div(decimal.NewFromInt(100)).String(), "amount": tax.String()})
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
		"delivery_id": deliveryID.String(), "order_id": orderID.String(),
		"document_id": deliveryNumber, "customer_ref": customerRef, "currency": currency,
		"lines": lines, "taxes": taxes, "discounts": discounts,
		"subtotal": subtotal.String(), "discount": discountTotal.String(),
		"tax": taxTotal.String(), "total": total.String(),
	}, nil
}

func BuildInvoiceWirePayload(ctx context.Context, tx db.Tx, tenantID, companyID, invoiceID, orderID uuid.UUID, currency string, subtotal, discountTotal, taxTotal, total decimal.Decimal) (map[string]any, error) {
	rows, err := tx.Query(ctx, `
			SELECT customers.customer_ref,sales_invoices.invoice_number,
			       sales_invoice_lines.id,products.item_ref,products.name,sales_invoice_lines.quantity,
			       units_of_measure.code,sales_invoice_lines.unit_price,sales_invoice_lines.net_amount,
			       COALESCE(NULLIF(sales_order_lines.tax_code,''),products.tax_code,''),COALESCE(sales_order_lines.tax_rate,0),
			       sales_invoice_lines.tax,sales_invoice_lines.discount
			FROM sales_invoices
			JOIN customers ON customers.id=sales_invoices.customer_id
			JOIN sales_invoice_lines ON sales_invoice_lines.invoice_id=sales_invoices.id
			LEFT JOIN products ON products.id=sales_invoice_lines.product_id
			LEFT JOIN sales_order_lines ON sales_order_lines.id=sales_invoice_lines.order_line_id
			LEFT JOIN units_of_measure ON units_of_measure.id=sales_order_lines.uom_id
			WHERE sales_invoices.id=$1 AND sales_invoices.tenant_id=$2 AND sales_invoices.company_id=$3
			ORDER BY sales_invoice_lines.id`,
		invoiceID, tenantID, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := make([]map[string]string, 0)
	taxes := make([]map[string]string, 0)
	discounts := make([]map[string]string, 0)
	var customerRef, invoiceNumber string
	for rows.Next() {
		var lineID uuid.UUID
		var itemRef, description, unit, taxCode string
		var quantity, unitPrice, netAmount, taxRate, taxAmount, discount decimal.Decimal
		if err := rows.Scan(&customerRef, &invoiceNumber, &lineID, &itemRef, &description, &quantity,
			&unit, &unitPrice, &netAmount, &taxCode, &taxRate, &taxAmount, &discount); err != nil {
			return nil, err
		}
		if itemRef == "" {
			return nil, fmt.Errorf("invoice line %s is missing product item_ref", lineID)
		}
		if unit == "" {
			return nil, fmt.Errorf("invoice line %s is missing unit code", lineID)
		}
		base := quantity.Mul(unitPrice).Round(4)
		if !base.Sub(discount).Equal(netAmount) {
			return nil, fmt.Errorf("invoice line %s has inconsistent net amount", lineID)
		}
		if (!taxAmount.IsZero() || !taxRate.IsZero()) && taxCode == "" {
			return nil, fmt.Errorf("invoice line %s is missing tax_code", lineID)
		}
		lines = append(lines, map[string]string{
			"line_id": lineID.String(), "item_ref": itemRef, "description": description,
			"quantity": quantity.String(), "unit": unit, "unit_price": unitPrice.String(),
			"net_amount": netAmount.String(),
		})
		if !taxAmount.IsZero() || !taxRate.IsZero() {
			taxes = append(taxes, map[string]string{"tax_code": taxCode, "rate": taxRate.Div(decimal.NewFromInt(100)).String(), "amount": taxAmount.String()})
		}
		if !discount.IsZero() {
			discounts = append(discounts, map[string]string{"line_id": lineID.String(), "amount": discount.String()})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(lines) == 0 || customerRef == "" || invoiceNumber == "" {
		return nil, fmt.Errorf("invoice wire payload requires customer, document, and lines")
	}
	return map[string]any{
		"currency": currency, "customer_ref": customerRef, "document_id": invoiceNumber,
		"order_id": orderID.String(), "invoice_id": invoiceID.String(),
		"lines": lines, "taxes": taxes, "discounts": discounts,
		"total": total.String(), "subtotal": subtotal.String(),
		"discount": discountTotal.String(), "tax": taxTotal.String(),
	}, nil
}
