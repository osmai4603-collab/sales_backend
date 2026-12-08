// Package sales_reporting owns asynchronous sales read models and reporting queries.
package sales_reporting

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	reportingprojections "github.com/osmai4603-collab/sales_backend/internal/modules/sales_reporting/internal/projections"
	reportingqueries "github.com/osmai4603-collab/sales_backend/internal/modules/sales_reporting/internal/queries"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
)

type ReportingQueries struct {
	DB db.Querier
}

type SalesSummary = reportingqueries.SalesSummary
type FulfillmentBacklog = reportingqueries.FulfillmentBacklog
type CommercialAging = reportingqueries.CommercialAging

func (q ReportingQueries) GetSalesSummary(ctx context.Context, tenantID, companyID uuid.UUID, from, to string) (SalesSummary, error) {
	return reportingqueries.GetSalesSummary(ctx, q.DB, tenantID, companyID, from, to)
}

func (q ReportingQueries) GetFulfillmentBacklog(ctx context.Context, tenantID, companyID uuid.UUID) (FulfillmentBacklog, error) {
	return reportingqueries.GetFulfillmentBacklog(ctx, q.DB, tenantID, companyID)
}

func (q ReportingQueries) GetCommercialAging(ctx context.Context, tenantID, companyID uuid.UUID, page, pageSize int) ([]CommercialAging, error) {
	return reportingqueries.GetCommercialAging(ctx, q.DB, tenantID, companyID, page, pageSize)
}

type ProjectionEvent = reportingprojections.ProjectionEvent

func ApplyProjection(ctx context.Context, dbq db.Querier, event ProjectionEvent) error {
	return reportingprojections.ApplyProjection(ctx, dbq, event)
}

func applyProjectionTx(ctx context.Context, tx db.Tx, event ProjectionEvent) error {
	return reportingprojections.ApplyProjectionTx(ctx, tx, event)
}

func projectionMetrics(payload []byte) (string, string, *string, error) {
	return reportingprojections.Metrics(payload)
}

func enqueueProjectionHandler(ctx context.Context, tx db.Tx, event eventbus.Event) error {
	return reportingprojections.EnqueueHandler(ctx, tx, event)
}

func RegisterProjectionHandlers(registrar eventbus.HandlerRegistrar) error {
	return reportingprojections.RegisterHandlers(registrar)
}

func RunProjectionWorker(ctx context.Context, dbq db.Querier) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		processed, err := reportingprojections.ProcessNext(ctx, dbq)
		if err != nil {
			log.Printf("process sales reporting outbox: %v", err)
		}
		if processed && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
