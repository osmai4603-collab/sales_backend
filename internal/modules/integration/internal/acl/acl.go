package acl

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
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

type FinancialLine struct {
	LineID      string `json:"line_id,omitempty"`
	ItemRef     string `json:"item_ref,omitempty"`
	Description string `json:"description,omitempty"`
	Quantity    string `json:"quantity,omitempty"`
	Unit        string `json:"unit,omitempty"`
	UnitPrice   string `json:"unit_price,omitempty"`
	NetAmount   string `json:"net_amount,omitempty"`
}

type FinancialPayload struct {
	Currency          string              `json:"currency,omitempty"`
	CustomerRef       string              `json:"customer_ref,omitempty"`
	DocumentID        string              `json:"document_id,omitempty"`
	OrderID           string              `json:"order_id,omitempty"`
	DeliveryID        string              `json:"delivery_id,omitempty"`
	OriginalInvoiceID string              `json:"original_invoice_id,omitempty"`
	Lines             []FinancialLine     `json:"lines,omitempty"`
	Taxes             []FinancialTax      `json:"taxes,omitempty"`
	Discounts         []FinancialDiscount `json:"discounts,omitempty"`
	Totals            *FinancialTotals    `json:"totals,omitempty"`
}

type FinancialTax struct {
	TaxCode string `json:"tax_code,omitempty"`
	Rate    string `json:"rate,omitempty"`
	Amount  string `json:"amount,omitempty"`
}

type FinancialDiscount struct {
	LineID string `json:"line_id,omitempty"`
	Reason string `json:"reason,omitempty"`
	Amount string `json:"amount,omitempty"`
}

type FinancialTotals struct {
	Subtotal string `json:"subtotal"`
	Discount string `json:"discount"`
	Tax      string `json:"tax"`
	Total    string `json:"total"`
}

type InboundWireEvent struct {
	EventType      string           `json:"event_type"`
	SchemaVersion  string           `json:"schema_version"`
	TenantID       string           `json:"tenant_id"`
	CompanyID      string           `json:"company_id"`
	LedgerID       string           `json:"ledger_id,omitempty"`
	SourceEventID  string           `json:"source_event_id"`
	IdempotencyKey string           `json:"idempotency_key"`
	OrderingKey    string           `json:"ordering_key"`
	OccurredAt     time.Time        `json:"occurred_at"`
	EffectiveAt    time.Time        `json:"effective_at"`
	Payload        FinancialPayload `json:"payload"`
}

var eventTypes = map[string]string{
	"OrderConfirmed":          "sales.order.confirmed",
	"DeliveryCompleted":       "sales.delivery.completed",
	"InvoiceCommercialPosted": "sales.invoice.posted",
	"CreditNoteIssued":        "sales.credit_note.issued",
	"DebitNoteIssued":         "sales.debit_note.issued",
	"AdvanceReceived":         "sales.advance.received",
	"CustomerPaymentRecorded": "sales.payment.received",
	"SalesRefundIssued":       "sales.refund.issued",
	"RefundIssued":            "sales.refund.issued",
}

func EventTypes() []string {
	result := make([]string, 0, len(eventTypes))
	for eventType := range eventTypes {
		result = append(result, eventType)
	}
	return result
}

func BuildOrderingKey(tenantID, companyID, aggregateID string) (string, error) {
	tenantID = strings.TrimSpace(tenantID)
	companyID = strings.TrimSpace(companyID)
	aggregateID = strings.TrimSpace(aggregateID)
	if tenantID == "" || aggregateID == "" {
		return "", fmt.Errorf("ordering key: tenant_id and aggregate_id are required")
	}
	company, err := uuid.Parse(companyID)
	if err != nil {
		return "", fmt.Errorf("ordering key: invalid company_id: %w", err)
	}
	key := fmt.Sprintf("%s:%s:sales:%s", tenantID, company.String(), aggregateID)
	if len(key) > 256 {
		return "", fmt.Errorf("ordering key: exceeds 256 characters")
	}
	return key, nil
}

func MapEvent(source SourceEvent) (InboundWireEvent, error) {
	if source.CompanyID == uuid.Nil || source.TenantID == uuid.Nil {
		return InboundWireEvent{}, fmt.Errorf("tenant_id and company_id are required")
	}
	if source.OccurredAt.IsZero() {
		return InboundWireEvent{}, fmt.Errorf("occurred_at is required")
	}
	if source.AggregateID == uuid.Nil {
		return InboundWireEvent{}, fmt.Errorf("aggregate_id is required")
	}
	effective := source.EffectiveAt
	if effective.IsZero() {
		effective = source.OccurredAt
	}
	wireType, ok := eventTypes[source.EventType]
	if !ok {
		return InboundWireEvent{}, fmt.Errorf("unsupported event type %q", source.EventType)
	}

	payloadJSON, err := json.Marshal(source.Payload)
	if err != nil {
		return InboundWireEvent{}, fmt.Errorf("marshal source payload: %w", err)
	}
	raw := map[string]any{}
	if err := json.Unmarshal(payloadJSON, &raw); err != nil {
		return InboundWireEvent{}, fmt.Errorf("decode source payload: %w", err)
	}
	if containsSupplierRef(raw) {
		return InboundWireEvent{}, fmt.Errorf("supplier_ref is prohibited for sales events")
	}

	var payload FinancialPayload
	if err := json.Unmarshal(payloadJSON, &payload); err != nil {
		return InboundWireEvent{}, fmt.Errorf("map financial payload: %w", err)
	}
	if payload.DocumentID == "" {
		for _, key := range eventDocumentKeys(source.EventType) {
			if id, ok := raw[key].(string); ok && id != "" {
				payload.DocumentID = id
				break
			}
		}
	}
	if payload.OriginalInvoiceID == "" {
		payload.OriginalInvoiceID = stringField(raw, "original_invoice_id")
	}
	if payload.OrderID == "" {
		payload.OrderID = stringField(raw, "order_id")
	}
	if payload.DeliveryID == "" {
		payload.DeliveryID = stringField(raw, "delivery_id")
	}
	if payload.Totals == nil {
		total := firstDecimal(raw, "total", "amount")
		if total != "" {
			payload.Totals = &FinancialTotals{
				Subtotal: firstDecimal(raw, "subtotal", "total", "amount"),
				Discount: defaultDecimal(raw, "discount"),
				Tax:      defaultDecimal(raw, "tax"),
				Total:    total,
			}
		}
	}
	if err := validateFinancialPayload(source.EventType, payload); err != nil {
		return InboundWireEvent{}, err
	}
	orderingKey, err := BuildOrderingKey(source.TenantID.String(), source.CompanyID.String(), source.AggregateID.String())
	if err != nil {
		return InboundWireEvent{}, err
	}
	sourceEventID := source.EventID
	if sourceEventID == uuid.Nil {
		sourceEventID = uuid.New()
	}
	return InboundWireEvent{
		EventType: wireType, SchemaVersion: "1.0",
		TenantID: source.TenantID.String(), CompanyID: source.CompanyID.String(),
		SourceEventID:  sourceEventID.String(),
		IdempotencyKey: fmt.Sprintf("sales:%s:%s:%s:%s:v1", source.TenantID, source.CompanyID, wireType, sourceEventID),
		OrderingKey:    orderingKey, OccurredAt: source.OccurredAt, EffectiveAt: effective, Payload: payload,
	}, nil
}

func validateFinancialPayload(eventType string, payload FinancialPayload) error {
	if payload.Currency == "" || payload.CustomerRef == "" || payload.DocumentID == "" || payload.Totals == nil {
		return fmt.Errorf("%s payload requires currency, customer_ref, document_id, and totals", eventType)
	}
	if eventRequiresLines(eventType) && len(payload.Lines) == 0 {
		return fmt.Errorf("%s payload requires financial lines", eventType)
	}
	if eventType == "CreditNoteIssued" && payload.OriginalInvoiceID == "" {
		return fmt.Errorf("credit note payload requires original_invoice_id")
	}
	lineSubtotal := decimal.Zero
	for index, line := range payload.Lines {
		quantity, err := decimal.NewFromString(line.Quantity)
		if err != nil || !quantity.IsPositive() {
			return fmt.Errorf("%s line %d requires a positive decimal quantity", eventType, index)
		}
		unitPrice, err := decimal.NewFromString(line.UnitPrice)
		if err != nil || unitPrice.IsNegative() {
			return fmt.Errorf("%s line %d requires a non-negative decimal unit_price", eventType, index)
		}
		netAmount, err := decimal.NewFromString(line.NetAmount)
		if err != nil || netAmount.IsNegative() || !unitPrice.Mul(quantity).Round(4).Equal(netAmount) {
			return fmt.Errorf("%s line %d has an invalid net_amount", eventType, index)
		}
		if line.ItemRef == "" {
			return fmt.Errorf("%s line %d requires item_ref", eventType, index)
		}
		lineSubtotal = lineSubtotal.Add(netAmount)
	}
	taxTotal := decimal.Zero
	for index, tax := range payload.Taxes {
		amount, err := decimal.NewFromString(tax.Amount)
		if err != nil || amount.IsNegative() || tax.TaxCode == "" {
			return fmt.Errorf("%s tax %d requires tax_code and a non-negative decimal amount", eventType, index)
		}
		if tax.Rate != "" {
			rate, err := decimal.NewFromString(tax.Rate)
			if err != nil || rate.IsNegative() {
				return fmt.Errorf("%s tax %d has an invalid rate", eventType, index)
			}
		}
		taxTotal = taxTotal.Add(amount)
	}
	discountTotal := decimal.Zero
	for index, discount := range payload.Discounts {
		amount, err := decimal.NewFromString(discount.Amount)
		if err != nil || amount.IsNegative() {
			return fmt.Errorf("%s discount %d requires a non-negative decimal amount", eventType, index)
		}
		discountTotal = discountTotal.Add(amount)
	}
	subtotal, err := decimal.NewFromString(payload.Totals.Subtotal)
	if err != nil || (len(payload.Lines) > 0 && !subtotal.Equal(lineSubtotal)) {
		return fmt.Errorf("%s subtotal does not match financial lines", eventType)
	}
	discount, err := decimal.NewFromString(payload.Totals.Discount)
	if err != nil || !discount.Equal(discountTotal) {
		return fmt.Errorf("%s discount total does not match discounts", eventType)
	}
	tax, err := decimal.NewFromString(payload.Totals.Tax)
	if err != nil || !tax.Equal(taxTotal) {
		return fmt.Errorf("%s tax total does not match taxes", eventType)
	}
	total, err := decimal.NewFromString(payload.Totals.Total)
	if err != nil || !subtotal.Sub(discount).Add(tax).Equal(total) {
		return fmt.Errorf("%s total does not balance", eventType)
	}
	if eventRequiresPositiveTotal(eventType) && !total.IsPositive() {
		return fmt.Errorf("%s payload total must be positive", eventType)
	}
	return nil
}

func eventRequiresLines(eventType string) bool {
	switch eventType {
	case "AdvanceReceived", "CustomerPaymentRecorded", "SalesRefundIssued", "RefundIssued":
		return false
	default:
		return true
	}
}

func eventRequiresPositiveTotal(eventType string) bool {
	switch eventType {
	case "AdvanceReceived", "CustomerPaymentRecorded", "SalesRefundIssued", "RefundIssued":
		return true
	default:
		return false
	}
}

func eventDocumentKeys(eventType string) []string {
	switch eventType {
	case "OrderConfirmed":
		return []string{"order_id"}
	case "DeliveryCompleted":
		return []string{"delivery_id"}
	case "InvoiceCommercialPosted":
		return []string{"invoice_id"}
	case "CreditNoteIssued":
		return []string{"credit_note_id"}
	case "DebitNoteIssued":
		return []string{"debit_note_id"}
	case "AdvanceReceived":
		return []string{"payment_id"}
	case "CustomerPaymentRecorded":
		return []string{"payment_id"}
	case "SalesRefundIssued", "RefundIssued":
		return []string{"refund_id"}
	default:
		return nil
	}
}

func containsSupplierRef(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if strings.EqualFold(key, "supplier_ref") || containsSupplierRef(child) {
				return true
			}
		}
	case []any:
		for _, child := range typed {
			if containsSupplierRef(child) {
				return true
			}
		}
	}
	return false
}

func stringField(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return value
}

func firstDecimal(values map[string]any, keys ...string) string {
	for _, key := range keys {
		value := decimalString(values[key])
		if value != "" {
			return value
		}
	}
	return ""
}

func defaultDecimal(values map[string]any, key string) string {
	if value := decimalString(values[key]); value != "" {
		return value
	}
	return "0"
}

func decimalString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case json.Number:
		return typed.String()
	default:
		return ""
	}
}
