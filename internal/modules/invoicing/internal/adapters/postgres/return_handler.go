package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/audit"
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

		totalRows, err := tx.Query(ctx, `
			SELECT coalesce(sum(round((quantity*unit_price-discount),4)),0),
			       coalesce(sum(round((quantity*unit_price-discount)*tax_rate/100,4)),0)
			FROM sales_return_lines WHERE return_id=$1`,
			event.AggregateID)
		if err != nil {
			return err
		}
		if !totalRows.Next() {
			totalRows.Close()
			return fmt.Errorf("return %s has no lines", event.AggregateID)
		}
		var subtotal, tax decimal.Decimal
		if err := totalRows.Scan(&subtotal, &tax); err != nil {
			totalRows.Close()
			return err
		}
		if err := totalRows.Err(); err != nil {
			totalRows.Close()
			return err
		}
		totalRows.Close()
		total := subtotal.Add(tax).Round(4)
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
			 commercial_status,accounting_status,currency,subtotal,tax_total,total)
			VALUES ($1,$2,$3,$4,$5,$6,'COMMERCIAL_POSTED','PENDING',$7,$8,$9,$10)`,
			creditID, event.TenantID, event.CompanyID, customerID, *invoiceID, creditNumber,
			currency, subtotal, tax, total); err != nil {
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
			return publisher.PublishWithinTx(ctx, tx, eventbus.Event{
				Type: "CreditNoteIssued", TenantID: event.TenantID, CompanyID: event.CompanyID, AggregateID: creditID,
				Payload: map[string]any{
					"credit_note_id": creditID, "original_invoice_id": *invoiceID,
					"return_id": event.AggregateID, "currency": currency, "total": total.String(),
				},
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
