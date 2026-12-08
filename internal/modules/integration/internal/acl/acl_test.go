package acl

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMapInvoiceEventBuildsWireContract(t *testing.T) {
	tenantID, companyID, invoiceID, orderID, eventID := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC)
	event, err := MapEvent(SourceEvent{
		EventID: eventID, EventType: "InvoiceCommercialPosted", TenantID: tenantID,
		CompanyID: companyID, AggregateID: invoiceID, OccurredAt: now,
		Payload: map[string]any{
			"invoice_id": invoiceID.String(), "order_id": orderID.String(),
			"document_id": "INV-2026-8", "customer_ref": "customer-8", "currency": "KWD",
			"lines": []map[string]string{{
				"line_id": "line-1", "item_ref": "product-1", "quantity": "2.5",
				"unit": "PCS", "unit_price": "10.25", "net_amount": "25.625",
			}},
			"total": "25.625", "subtotal": "25.625", "discount": "0", "tax": "0",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if event.EventType != "sales.invoice.posted" || event.SchemaVersion != "1.0" {
		t.Fatalf("unexpected wire event identity: %+v", event)
	}
	if event.TenantID != tenantID.String() || event.CompanyID != companyID.String() ||
		event.SourceEventID != eventID.String() || event.OrderingKey != tenantID.String()+":"+companyID.String()+":sales:"+invoiceID.String() {
		t.Fatalf("wire event scope or ordering key is incorrect: %+v", event)
	}
	if event.Payload.DocumentID != "INV-2026-8" || event.Payload.CustomerRef != "customer-8" ||
		event.Payload.OrderID != orderID.String() || event.Payload.Totals == nil ||
		event.Payload.Totals.Total != "25.625" || len(event.Payload.Lines) != 1 ||
		event.Payload.Lines[0].Quantity != "2.5" {
		t.Fatalf("financial payload did not preserve source fields: %+v", event.Payload)
	}
	if event.Payload.Totals.Discount != "0" || event.Payload.Totals.Tax != "0" {
		t.Fatalf("missing totals were not represented as exact decimal strings: %+v", event.Payload.Totals)
	}
}

func TestMapEventPreservesTaxAndDiscountContract(t *testing.T) {
	event, err := MapEvent(SourceEvent{
		EventID: uuid.New(), EventType: "InvoiceCommercialPosted",
		TenantID: uuid.New(), CompanyID: uuid.New(), AggregateID: uuid.New(),
		OccurredAt: time.Now().UTC(),
		Payload: map[string]any{
			"document_id": "INV-2", "customer_ref": "customer-2", "currency": "SAR",
			"lines": []map[string]string{{
				"line_id": "line-1", "item_ref": "sku-2", "quantity": "2",
				"unit": "each", "unit_price": "10", "net_amount": "20",
			}},
			"taxes":     []map[string]string{{"tax_code": "VAT15", "rate": "0.15", "amount": "3"}},
			"discounts": []map[string]string{{"line_id": "line-1", "amount": "1"}},
			"subtotal":  "20", "discount": "1", "tax": "3", "total": "22",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(event.Payload.Taxes) != 1 || event.Payload.Taxes[0].TaxCode != "VAT15" ||
		event.Payload.Taxes[0].Rate != "0.15" || len(event.Payload.Discounts) != 1 ||
		event.Payload.Discounts[0].Amount != "1" || event.Payload.Totals.Total != "22" {
		t.Fatalf("financial details did not survive ACL mapping: %+v", event.Payload)
	}
}

func TestMapCreditNotePreservesOriginalInvoice(t *testing.T) {
	originalInvoiceID, creditNoteID := uuid.New(), uuid.New()
	event, err := MapEvent(SourceEvent{
		EventID: uuid.New(), EventType: "CreditNoteIssued", TenantID: uuid.New(),
		CompanyID: uuid.New(), AggregateID: creditNoteID, OccurredAt: time.Now().UTC(),
		Payload: map[string]any{
			"credit_note_id":      creditNoteID.String(),
			"document_id":         "CN-1",
			"original_invoice_id": originalInvoiceID.String(),
			"customer_ref":        "customer-1",
			"currency":            "YER",
			"lines": []map[string]string{{
				"line_id": "line-1", "item_ref": "item-1", "quantity": "1",
				"unit": "EA", "unit_price": "12.5", "net_amount": "12.5",
			}},
			"taxes":     []map[string]string{},
			"discounts": []map[string]string{},
			"subtotal":  "12.5",
			"discount":  "0",
			"tax":       "0",
			"total":     "12.5",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if event.EventType != "sales.credit_note.issued" ||
		event.Payload.OriginalInvoiceID != originalInvoiceID.String() ||
		event.Payload.DocumentID != "CN-1" ||
		event.Payload.Totals == nil || event.Payload.Totals.Total != "12.5" {
		t.Fatalf("credit-note mapping is incomplete: %+v", event)
	}
}

func TestMapCreditNoteRejectsMissingFinancialLines(t *testing.T) {
	_, err := MapEvent(SourceEvent{
		EventType: "CreditNoteIssued", TenantID: uuid.New(), CompanyID: uuid.New(),
		AggregateID: uuid.New(), OccurredAt: time.Now().UTC(),
		Payload: map[string]string{
			"credit_note_id": uuid.NewString(), "document_id": "CN-2",
			"original_invoice_id": uuid.NewString(), "customer_ref": "customer-2",
			"currency": "YER", "total": "5", "subtotal": "5", "discount": "0", "tax": "0",
		},
	})
	if err == nil || !strings.Contains(err.Error(), "financial lines") {
		t.Fatalf("expected credit-note contract validation error, got %v", err)
	}
}

func TestMapAdvanceAllowsNoLinesButRequiresPositiveTotals(t *testing.T) {
	event, err := MapEvent(SourceEvent{
		EventID: uuid.New(), EventType: "AdvanceReceived",
		TenantID: uuid.New(), CompanyID: uuid.New(), AggregateID: uuid.New(),
		OccurredAt: time.Now().UTC(),
		Payload: map[string]string{
			"payment_id": uuid.NewString(), "document_id": "ADV-1",
			"customer_ref": "customer-3", "currency": "YER", "amount": "15",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(event.Payload.Lines) != 0 || event.Payload.Totals == nil ||
		event.Payload.Totals.Subtotal != "15" || event.Payload.Totals.Total != "15" {
		t.Fatalf("unexpected advance financial payload: %+v", event.Payload)
	}
}

func TestMapEventRejectsSupplierReferenceAnywhere(t *testing.T) {
	_, err := MapEvent(SourceEvent{
		EventType: "InvoiceCommercialPosted", TenantID: uuid.New(), CompanyID: uuid.New(),
		AggregateID: uuid.New(), OccurredAt: time.Now(),
		Payload: map[string]any{"lines": []any{map[string]any{"supplier_ref": "vendor-1"}}},
	})
	if err == nil || !strings.Contains(err.Error(), "supplier_ref") {
		t.Fatalf("expected prohibited supplier_ref error, got %v", err)
	}
}

func TestMapEventRejectsIncompleteScopeAndTimestamp(t *testing.T) {
	base := SourceEvent{EventType: "OrderConfirmed", TenantID: uuid.New(), CompanyID: uuid.New(), AggregateID: uuid.New()}
	if _, err := MapEvent(base); err == nil || !strings.Contains(err.Error(), "occurred_at") {
		t.Fatalf("expected missing occurred_at error, got %v", err)
	}
	base.OccurredAt = time.Now()
	base.CompanyID = uuid.Nil
	if _, err := MapEvent(base); err == nil || !strings.Contains(err.Error(), "company_id") {
		t.Fatalf("expected missing company_id error, got %v", err)
	}
}

func TestMapEventRejectsUnknownType(t *testing.T) {
	_, err := MapEvent(SourceEvent{
		EventType: "UnexpectedAccountingEvent", TenantID: uuid.New(), CompanyID: uuid.New(),
		AggregateID: uuid.New(), OccurredAt: time.Now(),
	})
	if err == nil {
		t.Fatal("expected unmapped event type to be rejected")
	}
}

func TestMapAllAccountingEventTypes(t *testing.T) {
	tenantID, companyID, aggregateID, eventID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Now().UTC()
	cases := []struct {
		eventType     string
		wireType      string
		payload       map[string]any
		requiresLines bool
		wantTotal     string
	}{
		{"OrderConfirmed", "sales.order.confirmed", map[string]any{"order_id": aggregateID.String()}, true, "11"},
		{"DeliveryCompleted", "sales.delivery.completed", map[string]any{"delivery_id": aggregateID.String()}, true, "11"},
		{"InvoiceCommercialPosted", "sales.invoice.posted", map[string]any{"invoice_id": aggregateID.String()}, true, "11"},
		{"CreditNoteIssued", "sales.credit_note.issued", map[string]any{"credit_note_id": aggregateID.String(), "original_invoice_id": uuid.NewString()}, true, "11"},
		{"DebitNoteIssued", "sales.debit_note.issued", map[string]any{"debit_note_id": aggregateID.String()}, true, "11"},
		{"AdvanceReceived", "sales.advance.received", map[string]any{"payment_id": aggregateID.String()}, false, "10"},
		{"CustomerPaymentRecorded", "sales.payment.received", map[string]any{"payment_id": aggregateID.String()}, false, "10"},
		{"SalesRefundIssued", "sales.refund.issued", map[string]any{"refund_id": aggregateID.String()}, false, "10"},
		{"RefundIssued", "sales.refund.issued", map[string]any{"refund_id": aggregateID.String()}, false, "10"},
	}
	for _, tc := range cases {
		t.Run(tc.eventType, func(t *testing.T) {
			payload := tc.payload
			payload["document_id"] = tc.eventType + "-1"
			payload["customer_ref"] = "customer-contract"
			payload["currency"] = "USD"
			payload["subtotal"] = "10"
			payload["discount"] = "0"
			if tc.requiresLines {
				payload["tax"] = "1"
				payload["total"] = "11"
				payload["lines"] = []map[string]string{{"line_id": "line-1", "item_ref": "sku-1", "quantity": "1", "unit": "EA", "unit_price": "10", "net_amount": "10"}}
				payload["taxes"] = []map[string]string{{"tax_code": "VAT", "rate": "0.10", "amount": "1"}}
			} else {
				payload["tax"] = "0"
				payload["total"] = "10"
				payload["amount"] = "10"
			}
			event, err := MapEvent(SourceEvent{
				EventID: eventID, EventType: tc.eventType, TenantID: tenantID,
				CompanyID: companyID, AggregateID: aggregateID, OccurredAt: now, Payload: payload,
			})
			if err != nil {
				t.Fatal(err)
			}
			if event.EventType != tc.wireType || event.Payload.Totals == nil ||
				event.Payload.Totals.Subtotal == "" || event.Payload.Totals.Total != tc.wantTotal {
				t.Fatalf("unexpected contract mapping: %+v", event)
			}
		})
	}
}
