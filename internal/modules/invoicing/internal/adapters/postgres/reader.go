package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/contracts"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing/internal/domain"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type invoiceReader struct{}

func NewInvoiceReader() contracts.InvoiceReader { return invoiceReader{} }

func (invoiceReader) GetInvoiceSnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, invoiceID uuid.UUID) (*contracts.InvoiceSnapshot, error) {
	snapshot := &contracts.InvoiceSnapshot{ID: invoiceID}
	rows, err := tx.Query(ctx, `SELECT customer_id,company_id,currency,total,commercial_status,order_id,invoice_number FROM sales_invoices WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
		invoiceID, tenantID, companyID)
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		return nil, domain.ErrMissingOriginalInvoice
	}
	if err := rows.Scan(&snapshot.CustomerID, &snapshot.CompanyID, &snapshot.Currency, &snapshot.Total, &snapshot.CommercialStatus, &snapshot.OrderID, &snapshot.InvoiceNumber); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	lineRows, err := tx.Query(ctx, `SELECT id,product_id,quantity,unit_price,discount,tax FROM sales_invoice_lines WHERE invoice_id=$1`,
		invoiceID)
	if err != nil {
		return nil, err
	}
	defer lineRows.Close()
	for lineRows.Next() {
		line := domain.InvoiceLine{}
		if err := lineRows.Scan(&line.ID, &line.ProductID, &line.Quantity, &line.UnitPrice, &line.Discount, &line.Tax); err != nil {
			return nil, err
		}
		snapshot.Lines = append(snapshot.Lines, line)
	}
	return snapshot, lineRows.Err()
}

func (invoiceReader) GetCreditNoteSnapshotTx(ctx context.Context, tx db.Tx, tenantID, companyID, creditNoteID uuid.UUID) (*contracts.CreditNoteSnapshot, error) {
	rows, err := tx.Query(ctx, `SELECT customer_id,total,commercial_status FROM credit_notes WHERE id=$1 AND tenant_id=$2 AND company_id=$3 FOR UPDATE`,
		creditNoteID, tenantID, companyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, domain.ErrMissingOriginalInvoice
	}
	snapshot := &contracts.CreditNoteSnapshot{ID: creditNoteID}
	if err := rows.Scan(&snapshot.CustomerID, &snapshot.Total, &snapshot.CommercialStatus); err != nil {
		return nil, err
	}
	return snapshot, rows.Err()
}
