package integration

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
)

type captureTx struct {
	events []InboundWireEvent
}

func (tx *captureTx) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	if len(arguments) < 8 {
		return pgconn.CommandTag{}, nil
	}
	payload, ok := arguments[7].([]byte)
	if !ok {
		return pgconn.CommandTag{}, nil
	}
	var event InboundWireEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		return pgconn.CommandTag{}, err
	}
	tx.events = append(tx.events, event)
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

func (*captureTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

func TestRegisterOutboxSubscriberMapsRichCommercialEvents(t *testing.T) {
	bus := eventbus.New()
	if err := RegisterOutboxSubscriber(bus); err != nil {
		t.Fatal(err)
	}
	tx := &captureTx{}
	tenantID, companyID, aggregateID, eventID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	events := []eventbus.Event{
		{
			EventID: eventID, Type: "DeliveryCompleted", TenantID: tenantID, CompanyID: companyID, AggregateID: aggregateID,
			Payload: map[string]any{
				"delivery_id": aggregateID.String(), "document_id": "DEL-1", "customer_ref": "C-1", "currency": "KWD",
				"lines":    []map[string]string{{"line_id": uuid.NewString(), "item_ref": "P-1", "quantity": "1", "unit": "PCS", "unit_price": "10", "net_amount": "10"}},
				"subtotal": "10", "discount": "0", "tax": "0", "total": "10",
			},
		},
		{
			EventID: uuid.New(), Type: "InvoiceCommercialPosted", TenantID: tenantID, CompanyID: companyID, AggregateID: uuid.New(),
			Payload: map[string]any{
				"invoice_id": uuid.NewString(), "document_id": "INV-1", "customer_ref": "C-1", "currency": "KWD",
				"lines":    []map[string]string{{"line_id": uuid.NewString(), "item_ref": "P-1", "quantity": "1", "unit": "PCS", "unit_price": "10", "net_amount": "10"}},
				"subtotal": "10", "discount": "0", "tax": "0", "total": "10",
			},
		},
	}
	for _, event := range events {
		if err := bus.PublishWithinTx(context.Background(), tx, event); err != nil {
			t.Fatal(err)
		}
	}
	if len(tx.events) != 2 {
		t.Fatalf("expected two integration outbox events, got %d", len(tx.events))
	}
	if tx.events[0].EventType != "sales.delivery.completed" || tx.events[1].EventType != "sales.invoice.posted" {
		t.Fatalf("unexpected mapped event types: %v", tx.events)
	}
}
