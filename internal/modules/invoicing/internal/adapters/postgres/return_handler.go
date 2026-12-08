package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

func RegisterReturnApprovalHandler(registrar eventbus.HandlerRegistrar, publisher eventbus.EventBus, recorder audit.AuditRecorder, customerReader customers.CustomerReader, orderReader orders.OrderReader) error {
	return registrar.RegisterHandler("ReturnApproved", func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
		payload, ok := event.Payload.(map[string]any)
		if !ok {
			return fmt.Errorf("return approval event has invalid payload")
		}
		returnNumber, ok := payload["return_number"].(string)
		if !ok || returnNumber == "" {
			return fmt.Errorf("return approval event is missing return number")
		}
		invoiceID, err := uuidValue(payload["original_invoice_id"])
		if err != nil {
			return err
		}
		if invoiceID == nil {
			return nil
		}

		invoiceRows, err := tx.Query(ctx, `
			SELECT customer_id,currency,total,commercial_status
			FROM sales_invoices
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3
			FOR UPDATE`,
			*invoiceID, event.TenantID, event.CompanyID)
		if err != nil {
			return err
		}
		if !invoiceRows.Next() {
			invoiceRows.Close()
			return fmt.Errorf("original invoice %s not found", *invoiceID)
		}
		var customerID uuid.UUID
		var currency, invoiceStatus string
		var invoiceTotal decimal.Decimal
		if err := invoiceRows.Scan(&customerID, &currency, &invoiceTotal, &invoiceStatus); err != nil {
			invoiceRows.Close()
			return err
		}
		if err := invoiceRows.Err(); err != nil {
			invoiceRows.Close()
			return err
		}
		invoiceRows.Close()
		if invoiceStatus != "COMMERCIAL_POSTED" {
			return fmt.Errorf("original invoice %s is not commercially posted", *invoiceID)
		}
		if customerReader == nil {
			return fmt.Errorf("customer reader is required for return approval")
		}
		customerRef, err := customerReader.GetCustomerRef(ctx, tx, event.TenantID, event.CompanyID, customerID)
		if err != nil {
			return fmt.Errorf("read customer reference for return: %w", err)
		}

		creditNumber := "CN-" + returnNumber
		existingRows, err := tx.Query(ctx, `
			SELECT id FROM credit_notes
			WHERE tenant_id=$1 AND company_id=$2 AND credit_note_number=$3`,
			event.TenantID, event.CompanyID, creditNumber)
		if err != nil {
			return err
		}
		exists := existingRows.Next()
		if err := existingRows.Err(); err != nil {
			existingRows.Close()
			return err
		}
		existingRows.Close()
		if exists {
			return nil
		}

		requestedLines, err := returnAdjustmentLines(payload["lines"], event.AggregateID)
		if err != nil {
			return err
		}
		adjustment, err := prepareInvoiceAdjustment(ctx, tx, orderReader, *invoiceID, event.TenantID, event.CompanyID, requestedLines, true)
		if err != nil {
			return err
		}
		subtotal, tax, total := adjustment.subtotal, adjustment.tax, adjustment.total
		if !total.IsPositive() {
			return fmt.Errorf("return %s has no positive credit amount", event.AggregateID)
		}

		creditedRows, err := tx.Query(ctx, `SELECT coalesce(sum(total),0) FROM credit_notes WHERE original_invoice_id=$1`, *invoiceID)
		if err != nil {
			return err
		}
		var alreadyCredited decimal.Decimal
		if creditedRows.Next() {
			if err := creditedRows.Scan(&alreadyCredited); err != nil {
				creditedRows.Close()
				return err
			}
		}
		if err := creditedRows.Err(); err != nil {
			creditedRows.Close()
			return err
		}
		creditedRows.Close()
		if alreadyCredited.Add(total).GreaterThan(invoiceTotal) {
			return fmt.Errorf("return %s credit exceeds original invoice total", event.AggregateID)
		}

		creditID := uuid.New()
		if _, err := tx.Exec(ctx, `
			INSERT INTO credit_notes
			(id,tenant_id,company_id,customer_id,original_invoice_id,credit_note_number,
			 commercial_status,accounting_status,currency,subtotal,discount_total,tax_total,total)
			VALUES ($1,$2,$3,$4,$5,$6,'COMMERCIAL_POSTED','PENDING',$7,$8,$9,$10,$11)`,
			creditID, event.TenantID, event.CompanyID, customerID, *invoiceID, creditNumber,
			currency, subtotal, adjustment.discount, tax, total); err != nil {
			return err
		}
		if err := persistInvoiceAdjustment(ctx, tx, "credit_note_lines", "credit_note_id", creditID, adjustment.lines); err != nil {
			return err
		}
		if recorder != nil {
			actorID, correlationID, err := eventAuditMetadata(event.Payload)
			if err != nil {
				return err
			}
			if err := recorder.RecordStateTransition(ctx, tx, audit.TransitionEntry{
				TenantID: event.TenantID, CompanyID: event.CompanyID, AggregateType: "credit_note", AggregateID: creditID,
				FromStatus: "None", ToStatus: "COMMERCIAL_POSTED", ActorID: actorID, CorrelationID: correlationID,
			}); err != nil {
				return err
			}
		}
		if publisher != nil {
			wirePayload := adjustment.wirePayload("credit_note_id", creditID, creditNumber, *invoiceID, customerRef, currency)
			wirePayload["return_id"] = event.AggregateID.String()
			return publisher.PublishWithinTx(ctx, tx, eventbus.Event{
				Type: "CreditNoteIssued", TenantID: event.TenantID, CompanyID: event.CompanyID, AggregateID: creditID,
				Payload: wirePayload,
			})
		}
		return nil
	})
}

func uuidValue(value any) (*uuid.UUID, error) {
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case uuid.UUID:
		return &typed, nil
	case *uuid.UUID:
		return typed, nil
	case string:
		if typed == "" {
			return nil, nil
		}
		id, err := uuid.Parse(typed)
		if err != nil {
			return nil, fmt.Errorf("parse return invoice id: %w", err)
		}
		return &id, nil
	default:
		return nil, fmt.Errorf("return approval event has invalid invoice id")
	}
}

func returnAdjustmentLines(value any, returnID uuid.UUID) ([]domain.InvoiceAdjustmentLine, error) {
	var rawLines []map[string]string
	switch typed := value.(type) {
	case []map[string]string:
		rawLines = typed
	case []any:
		for _, raw := range typed {
			line, ok := raw.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("return %s event has invalid line", returnID)
			}
			normalized := make(map[string]string, len(line))
			for key, field := range line {
				if text, ok := field.(string); ok {
					normalized[key] = text
				}
			}
			rawLines = append(rawLines, normalized)
		}
	default:
		return nil, fmt.Errorf("return %s event is missing lines", returnID)
	}
	result := make([]domain.InvoiceAdjustmentLine, 0, len(rawLines))
	for _, line := range rawLines {
		id, err := uuid.Parse(line["invoice_line_id"])
		if err != nil {
			return nil, fmt.Errorf("return %s line is missing a valid invoice line id: %w", returnID, err)
		}
		quantity, err := decimal.NewFromString(line["quantity"])
		if err != nil {
			return nil, fmt.Errorf("parse return %s line quantity: %w", returnID, err)
		}
		result = append(result, domain.InvoiceAdjustmentLine{InvoiceLineID: id, Quantity: quantity})
	}
	return result, nil
}

func eventAuditMetadata(payload any) (uuid.UUID, string, error) {
	values, ok := payload.(map[string]any)
	if !ok {
		return uuid.Nil, "", fmt.Errorf("return approval event has invalid payload")
	}
	var actorID uuid.UUID
	switch value := values["actor_id"].(type) {
	case uuid.UUID:
		actorID = value
	case string:
		id, err := uuid.Parse(value)
		if err != nil {
			return uuid.Nil, "", fmt.Errorf("parse return approval actor id: %w", err)
		}
		actorID = id
	default:
		return uuid.Nil, "", fmt.Errorf("return approval event is missing actor id")
	}
	correlationID, ok := values["correlation_id"].(string)
	if !ok || correlationID == "" || actorID == uuid.Nil {
		return uuid.Nil, "", fmt.Errorf("return approval event is missing audit metadata")
	}
	return actorID, correlationID, nil
}
