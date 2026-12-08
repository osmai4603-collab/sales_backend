package sales_reporting

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/eventbus"
)

type projectionTx struct {
	query      string
	args       []any
	statements []string
}

func (tx *projectionTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	tx.query = query
	tx.args = args
	tx.statements = append(tx.statements, query)
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}
func (*projectionTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("unexpected query")
}

var _ db.Tx = (*projectionTx)(nil)

func TestProjectionMetricsPreserveDecimalPrecision(t *testing.T) {
	amount, quantity, status, err := projectionMetrics([]byte(`{"total":"123456789012345.6789","fulfillment_status":"Completed","lines":[{"quantity":"0.1"},{"ordered_quantity":"0.2"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if amount != "123456789012345.6789" || quantity != "0.3" {
		t.Fatalf("metrics lost decimal precision: amount=%s quantity=%s", amount, quantity)
	}
	if status == nil || *status != "Completed" {
		t.Fatalf("status = %v, want Completed", status)
	}
}

func TestProjectionMetricsRejectInvalidFinancialDecimals(t *testing.T) {
	if _, _, _, err := projectionMetrics([]byte(`{"amount":"not-a-decimal"}`)); err == nil {
		t.Fatal("expected invalid financial amount to fail")
	}
}

func TestApplyProjectionTxIsIdempotentByEventID(t *testing.T) {
	tx := &projectionTx{}
	eventID, tenantID, companyID, aggregateID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	err := applyProjectionTx(context.Background(), tx, ProjectionEvent{
		EventID: eventID, EventType: "InvoiceCommercialPosted", TenantID: tenantID,
		CompanyID: companyID, AggregateID: aggregateID, Payload: []byte(`{"total":"10.2500"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	statements := strings.Join(tx.statements, "\n")
	if !strings.Contains(statements, "ON CONFLICT (event_id) DO NOTHING") ||
		!strings.Contains(statements, "INSERT INTO sales_report_projections") {
		t.Fatalf("projection insert is not idempotent: %s", statements)
	}
	if tx.args[0] != eventID || tx.args[4] != aggregateID || tx.args[6] != "10.25" {
		t.Fatalf("unexpected projection args: %#v", tx.args)
	}
}

type projectionRegistrar struct {
	handlers map[string]eventbus.Handler
}

func (registrar *projectionRegistrar) RegisterHandler(eventType string, handler eventbus.Handler) error {
	if registrar.handlers == nil {
		registrar.handlers = make(map[string]eventbus.Handler)
	}
	registrar.handlers[eventType] = handler
	return nil
}

func TestProjectionHandlersEnqueueInsteadOfProjectingInBusinessTransaction(t *testing.T) {
	registrar := &projectionRegistrar{}
	if err := RegisterProjectionHandlers(registrar); err != nil {
		t.Fatal(err)
	}
	tx := &projectionTx{}
	event := eventbus.Event{
		EventID: uuid.New(), Type: "InvoiceCommercialPosted", TenantID: uuid.New(),
		CompanyID: uuid.New(), AggregateID: uuid.New(), Payload: map[string]string{"total": "10.25"},
	}
	handler := registrar.handlers[event.Type]
	if handler == nil {
		t.Fatalf("no handler registered for %s", event.Type)
	}
	if err := handler(context.Background(), tx, event); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tx.query, "INSERT INTO sales_reporting_outbox") {
		t.Fatalf("handler did not enqueue the reporting event: %s", tx.query)
	}
	if strings.Contains(tx.query, "sales_report_projections") {
		t.Fatalf("handler applied the projection in the business transaction: %s", tx.query)
	}
	if tx.args[0] != event.EventID || tx.args[1] != event.Type {
		t.Fatalf("unexpected outbox args: %#v", tx.args)
	}
}

func TestReportingQueriesRequireTenantAndCompanyScope(t *testing.T) {
	q := ReportingQueries{}
	validID := uuid.New()
	if _, err := q.GetSalesSummary(context.Background(), uuid.Nil, validID, "2026-12-01", "2026-12-08"); err == nil {
		t.Fatal("sales summary accepted an empty tenant scope")
	}
	if _, err := q.GetFulfillmentBacklog(context.Background(), validID, uuid.Nil); err == nil {
		t.Fatal("backlog accepted an empty company scope")
	}
	if _, err := q.GetCommercialAging(context.Background(), uuid.Nil, validID, 1, 50); err == nil {
		t.Fatal("aging accepted an empty tenant scope")
	}
}

func TestSalesSummaryRejectsInvalidDateRange(t *testing.T) {
	q := ReportingQueries{}
	tenantID, companyID := uuid.New(), uuid.New()
	if _, err := q.GetSalesSummary(context.Background(), tenantID, companyID, "2026-12-08", "2026-12-01"); err == nil {
		t.Fatal("sales summary accepted a reversed date range")
	}
}
