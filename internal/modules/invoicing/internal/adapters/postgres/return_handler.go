package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
	"github.com/shopspring/decimal"
)

func RegisterReturnApprovalHandler(registrar eventbus.HandlerRegistrar, publisher eventbus.EventBus, recorder audit.AuditRecorder) error {
	return registrar.RegisterHandler("ReturnApproved", func(ctx context.Context, tx db.Tx, event eventbus.Event) error {
		rows, err := tx.Query(ctx, `
			SELECT return_number,original_invoice_id
			FROM sales_returns
			WHERE id=$1 AND tenant_id=$2 AND company_id=$3 AND status='Inspected'
			FOR UPDATE`,
			event.AggregateID, event.TenantID, event.CompanyID)
		if err != nil {
			return err
		}
		if !rows.Next() {
			rows.Close()
			return fmt.Errorf("inspected return %s not found", event.AggregateID)
		}
		var returnNumber string
		var invoiceID *uuid.UUID
		if err := rows.Scan(&returnNumber, &invoiceID); err != nil {
			rows.Close()
			return err
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if invoiceID == nil {
			return nil
		}

		invoiceRows, err := tx.Query(ctx, `
			SELECT sales_invoices.customer_id,sales_invoices.currency,sales_invoices.total,
			       sales_invoices.commercial_status,customers.customer_ref
			FROM sales_invoices
			JOIN customers ON customers.id=sales_invoices.customer_id
			WHERE sales_invoices.id=$1 AND sales_invoices.tenant_id=$2 AND sales_invoices.company_id=$3
			FOR UPDATE OF sales_invoices`,
			*invoiceID, event.TenantID, event.CompanyID)
		if err != nil {
			return err
		}
		if !invoiceRows.Next() {
			invoiceRows.Close()
			return fmt.Errorf("original invoice %s not found", *invoiceID)
		}
		var customerID uuid.UUID
		var currency, invoiceStatus, customerRef string
		var invoiceTotal decimal.Decimal
		if err := invoiceRows.Scan(&customerID, &currency, &invoiceTotal, &invoiceStatus, &customerRef); err != nil {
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

		returnLineRows, err := tx.Query(ctx, `
			SELECT invoice_line_id,quantity FROM sales_return_lines
			WHERE return_id=$1 ORDER BY id`, event.AggregateID)
		if err != nil {
			return err
		}
		requestedLines := make([]domain.InvoiceAdjustmentLine, 0)
		for returnLineRows.Next() {
			var invoiceLineID *uuid.UUID
			var quantity decimal.Decimal
			if err := returnLineRows.Scan(&invoiceLineID, &quantity); err != nil {
				returnLineRows.Close()
				return err
			}
			if invoiceLineID == nil {
				returnLineRows.Close()
				return fmt.Errorf("return %s line is not linked to an invoice line", event.AggregateID)
			}
			requestedLines = append(requestedLines, domain.InvoiceAdjustmentLine{
				InvoiceLineID: *invoiceLineID, Quantity: quantity,
			})
		}
		if err := returnLineRows.Err(); err != nil {
			returnLineRows.Close()
			return err
		}
		returnLineRows.Close()
		adjustment, err := prepareInvoiceAdjustment(ctx, tx, *invoiceID, event.TenantID, event.CompanyID, requestedLines, true)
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
			payload := adjustment.wirePayload("credit_note_id", creditID, creditNumber, *invoiceID, customerRef, currency)
			payload["return_id"] = event.AggregateID.String()
			return publisher.PublishWithinTx(ctx, tx, eventbus.Event{
				Type: "CreditNoteIssued", TenantID: event.TenantID, CompanyID: event.CompanyID, AggregateID: creditID,
				Payload: payload,
			})
		}
		return nil
	})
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
