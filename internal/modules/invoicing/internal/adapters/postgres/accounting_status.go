package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

func UpdateDocumentAccountingStatus(ctx context.Context, uow db.UnitOfWork, eventType string, tenantID, companyID, documentID uuid.UUID, status string) error {
	return uow.WithinTx(ctx, func(tx db.Tx) error {
		var query string
		switch eventType {
		case "InvoiceCommercialPosted":
			query = `UPDATE sales_invoices SET accounting_status=$1 WHERE tenant_id=$2 AND company_id=$3 AND id=$4`
		case "CreditNoteIssued":
			query = `UPDATE credit_notes SET accounting_status=$1 WHERE tenant_id=$2 AND company_id=$3 AND id=$4`
		case "DebitNoteIssued":
			query = `UPDATE debit_notes SET accounting_status=$1 WHERE tenant_id=$2 AND company_id=$3 AND id=$4`
		default:
			return nil
		}
		_, err := tx.Exec(ctx, query, status, tenantID, companyID, documentID)
		return err
	})
}
