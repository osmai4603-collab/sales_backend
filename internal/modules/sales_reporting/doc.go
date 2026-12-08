// Package sales_reporting owns sales read models and reporting queries.
package sales_reporting

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportingQueries struct {
	Pool *pgxpool.Pool
}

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
	Operational bool      `json:"operational"`
	Source      string    `json:"source"`
}

func (q ReportingQueries) GetSalesSummary(ctx context.Context, tenantID, companyID uuid.UUID, from, to string) (SalesSummary, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return SalesSummary{}, fmt.Errorf("tenant_id and company_id are required")
	}
	var amount, quantity string
	err := q.Pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount)::text,'0'), COALESCE(SUM(quantity)::text,'0')
		FROM sales_report_projections
		WHERE tenant_id=$1 AND company_id=$2 AND metric_date BETWEEN $3::date AND $4::date`,
		tenantID, companyID, from, to).Scan(&amount, &quantity)
	if err != nil {
		return SalesSummary{}, err
	}
	return SalesSummary{TenantID: tenantID, CompanyID: companyID, Amount: amount, Quantity: quantity,
		Operational: true, FromDate: from, ToDate: to}, nil
}

func (q ReportingQueries) GetFulfillmentBacklog(ctx context.Context, tenantID, companyID uuid.UUID) (FulfillmentBacklog, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return FulfillmentBacklog{}, fmt.Errorf("tenant_id and company_id are required")
	}
	var deliveries, invoices int
	err := q.Pool.QueryRow(ctx, `
		SELECT
		  COUNT(*) FILTER (WHERE projection_type='sales.delivery.completed'),
		  COUNT(*) FILTER (WHERE projection_type='sales.invoice.posted')
		FROM sales_report_projections
		WHERE tenant_id=$1 AND company_id=$2`, tenantID, companyID).Scan(&deliveries, &invoices)
	if err != nil {
		return FulfillmentBacklog{}, err
	}
	return FulfillmentBacklog{TenantID: tenantID, CompanyID: companyID,
		PendingDeliveries: deliveries, PendingInvoices: invoices, Operational: true}, nil
}

func (q ReportingQueries) GetCommercialAging(ctx context.Context, tenantID, companyID uuid.UUID, page, pageSize int) ([]CommercialAging, error) {
	if tenantID == uuid.Nil || companyID == uuid.Nil {
		return nil, fmt.Errorf("tenant_id and company_id are required")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 50
	}
	rows, err := q.Pool.Query(ctx, `
		SELECT COALESCE(aggregate_id,'00000000-0000-0000-0000-000000000000'), amount::text,
		       created_at::text
		FROM sales_report_projections
		WHERE tenant_id=$1 AND company_id=$2 AND projection_type='sales.invoice.posted'
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4`, tenantID, companyID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]CommercialAging, 0)
	for rows.Next() {
		var item CommercialAging
		var asOf string
		if err := rows.Scan(&item.InvoiceID, &item.OpenAmount, &asOf); err != nil {
			return nil, err
		}
		item.TenantID, item.CompanyID = tenantID, companyID
		item.AsOf, item.Source = asOf, "sales_report_projections"
		item.Operational = true
		result = append(result, item)
	}
	return result, rows.Err()
}

type ProjectionEvent struct {
	EventID     uuid.UUID
	EventType   string
	TenantID    uuid.UUID
	CompanyID   uuid.UUID
	AggregateID uuid.UUID
	Payload     json.RawMessage
}

func ApplyProjection(ctx context.Context, pool *pgxpool.Pool, event ProjectionEvent) error {
	if event.EventID == uuid.Nil || event.TenantID == uuid.Nil || event.CompanyID == uuid.Nil {
		return fmt.Errorf("projection event scope is incomplete")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx, `
		INSERT INTO processed_reporting_events (event_id)
		VALUES ($1) ON CONFLICT (event_id) DO NOTHING`, event.EventID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return tx.Commit(ctx)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO sales_report_projections
		    (event_id,event_type,tenant_id,company_id,aggregate_id,projection_type,metric_date,payload)
		VALUES ($1,$2,$3,$4,$5,$2,CURRENT_DATE,$6::jsonb)`,
		event.EventID, event.EventType, event.TenantID, event.CompanyID, event.AggregateID, event.Payload)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}
