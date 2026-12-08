package contract

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestAccountingInboundContractEventTypes(t *testing.T) {
	baseURL := os.Getenv("ACCOUNTANT_INTEGRATION_URL")
	if baseURL == "" {
		t.Skip("ACCOUNTANT_INTEGRATION_URL is not configured; accounting contract gate is blocked")
	}
	tenantID, companyID := uuid.New(), uuid.New()
	cases := []struct {
		name          string
		eventType     string
		payload       map[string]any
		requiresLines bool
	}{
		{"order-confirmed", "sales.order.confirmed", map[string]any{"order_id": uuid.NewString()}, true},
		{"delivery-completed", "sales.delivery.completed", map[string]any{"delivery_id": uuid.NewString()}, true},
		{"invoice-posted", "sales.invoice.posted", map[string]any{"invoice_id": uuid.NewString()}, true},
		{"credit-note-issued", "sales.credit_note.issued", map[string]any{"credit_note_id": uuid.NewString(), "original_invoice_id": uuid.NewString()}, true},
		{"debit-note-issued", "sales.debit_note.issued", map[string]any{"debit_note_id": uuid.NewString()}, true},
		{"advance-received", "sales.advance.received", map[string]any{"payment_id": uuid.NewString()}, false},
		{"customer-payment", "sales.payment.received", map[string]any{"payment_id": uuid.NewString()}, false},
		{"refund-issued", "sales.refund.issued", map[string]any{"refund_id": uuid.NewString()}, false},
	}
	client := &http.Client{Timeout: 15 * time.Second}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sourceEventID := uuid.New()
			payload := tc.payload
			payload["document_id"] = tc.name + "-1"
			payload["customer_ref"] = "contract-customer"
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
			body, err := json.Marshal(map[string]any{
				"event_type": tc.eventType, "schema_version": "1.0",
				"tenant_id": tenantID.String(), "company_id": companyID.String(),
				"source_event_id": sourceEventID.String(),
				"idempotency_key": "contract:" + sourceEventID.String(),
				"ordering_key":    tenantID.String() + ":" + companyID.String() + ":sales:" + sourceEventID.String(),
				"occurred_at":     time.Now().UTC(), "effective_at": time.Now().UTC(),
				"payload": payload,
			})
			if err != nil {
				t.Fatal(err)
			}
			req, err := http.NewRequest(http.MethodPost, baseURL+"/v1/inbound/sales/events", bytes.NewReader(body))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", "contract:"+sourceEventID.String())
			req.Header.Set("X-Tenant-ID", tenantID.String())
			req.Header.Set("X-Company-ID", companyID.String())
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("contract endpoint unavailable: %v", err)
			}
			defer resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				t.Fatalf("contract rejected %s: HTTP %d", tc.eventType, resp.StatusCode)
			}
		})
	}
}

func TestCreditExposureEndpointContract(t *testing.T) {
	baseURL := os.Getenv("ACCOUNTANT_INTEGRATION_URL")
	if baseURL == "" {
		t.Skip("ACCOUNTANT_INTEGRATION_URL is not configured; credit exposure contract gate is blocked")
	}
	tenantID, companyID := uuid.New(), uuid.New()
	customerRef := "contract-customer"
	req, err := http.NewRequest(http.MethodGet,
		baseURL+"/v1/outbound/customers/"+customerRef+"/exposure", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Tenant-ID", tenantID.String())
	req.Header.Set("X-Company-ID", companyID.String())
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("credit exposure endpoint unavailable: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("credit exposure endpoint: HTTP %d", resp.StatusCode)
	}
	var body struct {
		TenantID          uuid.UUID `json:"tenant_id"`
		CompanyID         uuid.UUID `json:"company_id"`
		CustomerRef       string    `json:"customer_ref"`
		Currency          string    `json:"currency"`
		OpenARBalance     string    `json:"open_ar_balance"`
		OverdueAmount     string    `json:"overdue_amount"`
		OldestOverdueDays int       `json:"oldest_overdue_days"`
		AsOf              time.Time `json:"as_of"`
		SourceSequence    int64     `json:"source_sequence"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode credit exposure: %v", err)
	}
	if body.CustomerRef != customerRef || body.Currency == "" ||
		body.OpenARBalance == "" || body.OverdueAmount == "" ||
		body.OldestOverdueDays < 0 || body.SourceSequence <= 0 || body.AsOf.IsZero() {
		t.Fatalf("invalid credit exposure contract: %+v", body)
	}
}
