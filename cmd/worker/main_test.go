package main

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMapOutboxEventPreservesSourceEventID(t *testing.T) {
	sourceEventID, aggregateID := uuid.New(), uuid.New()
	event, err := mapOutboxEvent(outboxEvent{
		EventID: uuid.New(), SourceEventID: sourceEventID.String(),
		EventType: "InvoiceCommercialPosted", TenantID: uuid.New(),
		CompanyID: uuid.New(), Idempotency: "stable-key",
		CreatedAt: time.Now().UTC(),
		Payload: []byte(`{
			"invoice_id":"` + aggregateID.String() + `",
			"order_id":"` + uuid.NewString() + `",
			"document_id":"INV-1","customer_ref":"customer-1","currency":"YER",
			"lines":[{"line_id":"line-1","item_ref":"item-1","quantity":"2","unit":"EA","unit_price":"10","net_amount":"20"}],
			"taxes":[],"discounts":[],"total":"20","subtotal":"20","discount":"0","tax":"0"
		}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if event.SourceEventID != sourceEventID.String() {
		t.Fatalf("source event id = %q, want %q", event.SourceEventID, sourceEventID)
	}
	if event.IdempotencyKey != "stable-key" {
		t.Fatalf("idempotency key = %q, want stable-key", event.IdempotencyKey)
	}
	if event.EventType != "sales.invoice.posted" || event.Payload.DocumentID != "INV-1" {
		t.Fatalf("unexpected wire event mapping: %+v", event)
	}
}

func TestClassifyPublisherStatus(t *testing.T) {
	cases := map[int]string{
		200: "SUCCESS", 201: "SUCCESS", 400: "ADMIN_ACTION_REQUIRED",
		422: "ADMIN_ACTION_REQUIRED", 408: "RETRY", 429: "RETRY",
		500: "RETRY", 503: "RETRY", 404: "ADMIN_ACTION_REQUIRED",
	}
	for status, want := range cases {
		if got := classifyPublisherStatus(status); got != want {
			t.Fatalf("status %d: got %q, want %q", status, got, want)
		}
	}
}

func TestKnownAccountingStatuses(t *testing.T) {
	for _, status := range []string{"POSTED", "PARTIALLY_POSTED", "REJECTED", "RECONCILIATION_REQUIRED"} {
		if !isKnownAccountingStatus(status) {
			t.Fatalf("known status %q was rejected", status)
		}
	}
	if isKnownAccountingStatus("404") {
		t.Fatal("404 must not be accepted as an accounting status")
	}
}
