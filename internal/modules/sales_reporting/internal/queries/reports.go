package queries

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
)

type SalesSummary struct {
	TenantID    uuid.UUID `json:"tenant_id"`
	CompanyID   uuid.UUID `json:"company_id"`
	Amount      string    `json:"amount"`
	Quantity    string    `json:"quantity"`
	Operational bool      `json:"operational"`
	FromDate    string    `json:"from_date"`
	ToDate      string    `json:"to_date"`
}

type FulfillmentBacklog struct {
	TenantID          uuid.UUID `json:"tenant_id"`
	CompanyID         uuid.UUID `json:"company_id"`
	PendingDeliveries int       `json:"pending_deliveries"`
	PendingInvoices   int       `json:"pending_invoices"`
	Operational       bool      `json:"operational"`
}

type CommercialAging struct {
	TenantID    uuid.UUID `json:"tenant_id"`
	CompanyID   uuid.UUID `json:"company_id"`
	InvoiceID   uuid.UUID `json:"invoice_id"`
	OpenAmount  string    `json:"open_amount"`
	AsOf        string    `json:"as_of"`
	AgeDays     int       `json:"age_days"`
	Operational bool      `json:"operational"`
	Source      string    `json:"source"`
}

func GetSalesSummary(ctx context.Context, dbq db.Querier, tenantID, companyID uuid.UUID, from, to string) (SalesSummary, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return SalesSummary{}, fmt.Errorf("tenant_id and company_id are required")
	}
	if from == "" || to == "" || from > to {
		return SalesSummary{}, fmt.Errorf("valid from and to dates are required")
	}
	if dbq == nil {
		return SalesSummary{}, fmt.Errorf("reporting database is not configured")
	}
	var amount, quantity string
	err := dbq.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount)::text,'0'), COALESCE(SUM(quantity)::text,'0')
		FROM sales_report_projections
		WHERE tenant_id=$1 AND company_id=$2 AND projection_type='InvoiceCommercialPosted'
		  AND metric_date BETWEEN $3::date AND $4::date`,
		tenantID, companyID, from, to).Scan(&amount, &quantity)
	if err != nil {
		return SalesSummary{}, err
	}
	return SalesSummary{TenantID: tenantID, CompanyID: companyID, Amount: amount, Quantity: quantity,
		Operational: true, FromDate: from, ToDate: to}, nil
}

func GetFulfillmentBacklog(ctx context.Context, dbq db.Querier, tenantID, companyID uuid.UUID) (FulfillmentBacklog, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return FulfillmentBacklog{}, fmt.Errorf("tenant_id and company_id are required")
	}
	if dbq == nil {
		return FulfillmentBacklog{}, fmt.Errorf("reporting database is not configured")
	}
	var deliveries, invoices int
	err := dbq.QueryRow(ctx, `
		WITH confirmed_orders AS (
			SELECT DISTINCT aggregate_id FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2
			  AND projection_type='OrderConfirmed' AND aggregate_id IS NOT NULL
		)
		SELECT
		  COUNT(*) FILTER (WHERE NOT EXISTS (
			SELECT 1 FROM sales_report_projections completed
			WHERE completed.tenant_id=$1 AND completed.company_id=$2
			  AND completed.projection_type='OrderFulfillmentCompleted'
			  AND completed.aggregate_id=confirmed_orders.aggregate_id
		  )),
		  COUNT(*) FILTER (WHERE NOT EXISTS (
			SELECT 1 FROM sales_report_projections invoiced
			WHERE invoiced.tenant_id=$1 AND invoiced.company_id=$2
			  AND invoiced.projection_type='InvoiceCommercialPosted'
			  AND invoiced.payload->>'order_id'=confirmed_orders.aggregate_id::text
		  ))
		FROM confirmed_orders`, tenantID, companyID).Scan(&deliveries, &invoices)
	if err != nil {
		return FulfillmentBacklog{}, err
	}
	return FulfillmentBacklog{TenantID: tenantID, CompanyID: companyID,
		PendingDeliveries: deliveries, PendingInvoices: invoices, Operational: true}, nil
}

func GetCommercialAging(ctx context.Context, dbq db.Querier, tenantID, companyID uuid.UUID, page, pageSize int) ([]CommercialAging, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return nil, fmt.Errorf("tenant_id and company_id are required")
	}
	if dbq == nil {
		return nil, fmt.Errorf("reporting database is not configured")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	rows, err := dbq.Query(ctx, `
		WITH invoices AS (
			SELECT aggregate_id AS invoice_id, amount, metric_date, created_at
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2
			  AND projection_type='InvoiceCommercialPosted' AND aggregate_id IS NOT NULL
		),
		payments AS (
			SELECT payload->>'invoice_id' AS invoice_id, SUM(amount) AS amount
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2 AND projection_type='CustomerPaymentRecorded'
			GROUP BY payload->>'invoice_id'
		),
		credits AS (
			SELECT payload->>'original_invoice_id' AS invoice_id, SUM(amount) AS amount
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2 AND projection_type='CreditNoteIssued'
			GROUP BY payload->>'original_invoice_id'
		),
		debits AS (
			SELECT payload->>'original_invoice_id' AS invoice_id, SUM(amount) AS amount
			FROM sales_report_projections
			WHERE tenant_id=$1 AND company_id=$2 AND projection_type='DebitNoteIssued'
			GROUP BY payload->>'original_invoice_id'
		)
		SELECT invoices.invoice_id,
		       (invoices.amount-COALESCE(payments.amount,0)-COALESCE(credits.amount,0)+COALESCE(debits.amount,0))::text,
		       invoices.created_at::text,
		       GREATEST(CURRENT_DATE-invoices.metric_date,0)
		FROM invoices
		LEFT JOIN payments ON payments.invoice_id=invoices.invoice_id::text
		LEFT JOIN credits ON credits.invoice_id=invoices.invoice_id::text
		LEFT JOIN debits ON debits.invoice_id=invoices.invoice_id::text
		WHERE invoices.amount-COALESCE(payments.amount,0)-COALESCE(credits.amount,0)+COALESCE(debits.amount,0)>0
		ORDER BY invoices.metric_date,invoices.created_at
		LIMIT $3 OFFSET $4`,
		tenantID, companyID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]CommercialAging, 0)
	for rows.Next() {
		var item CommercialAging
		if err := rows.Scan(&item.InvoiceID, &item.OpenAmount, &item.AsOf, &item.AgeDays); err != nil {
			return nil, err
		}
		item.TenantID, item.CompanyID = tenantID, companyID
		item.Source = "sales_report_projections"
		item.Operational = true
		result = append(result, item)
	}
	return result, rows.Err()
}
