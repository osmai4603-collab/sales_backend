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
	query string
	args  []any
}

func (tx *projectionTx) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	tx.query = query
	tx.args = args
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}

func (*projectionTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	panic("unexpected query")
}

var _ db.Tx = (*projectionTx)(nil)

func TestProjectionMetricsPreserveDecimalPrecision(t *testing.T) {
	amount, quantity, status, err := projectionMetrics([]byte(`{
		"total":"123456789012345.6789",
		"fulfillment_status":"Completed",
		"lines":[{"quantity":"0.1"},{"ordered_quantity":"0.2"}]
	}`))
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

func TestProjectionHandlerIsIdempotentByEventID(t *testing.T) {
	tx := &projectionTx{}
	eventID, tenantID, companyID, aggregateID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	err := projectionHandler(context.Background(), tx, eventbus.Event{
		EventID: eventID, Type: "InvoiceCommercialPosted", TenantID: tenantID,
		CompanyID: companyID, AggregateID: aggregateID,
		Payload: map[string]string{"total": "10.2500"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tx.query, "ON CONFLICT (event_id) DO NOTHING") {
		t.Fatalf("projection insert is not idempotent: %s", tx.query)
	}
	if tx.args[0] != eventID || tx.args[4] != aggregateID || tx.args[6] != "10.25" {
		t.Fatalf("unexpected projection args: %#v", tx.args)
	}
}
