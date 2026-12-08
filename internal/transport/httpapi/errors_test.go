package httpapi

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestWriteErrorHidesPostgresDetails(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	rec := httptest.NewRecorder()
	rec.Header().Set("X-Correlation-ID", "corr-123")

	WriteError(rec, req, &pgconn.PgError{
		Code:           "23505",
		Message:        "duplicate key value violates unique constraint",
		ConstraintName: "customers_private_constraint",
	}, http.StatusUnprocessableEntity)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	for _, privateValue := range []string{"duplicate key", "customers_private_constraint", "23505"} {
		if strings.Contains(rec.Body.String(), privateValue) {
			t.Errorf("response leaked %q: %s", privateValue, rec.Body.String())
		}
	}
	if !strings.Contains(rec.Body.String(), `"code":"internal_error"`) ||
		!strings.Contains(rec.Body.String(), `"correlation_id":"corr-123"`) {
		t.Fatalf("response does not match the error contract: %s", rec.Body.String())
	}
}

func TestWriteErrorPreservesSafeClientStatuses(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
	rec := httptest.NewRecorder()

	WriteError(rec, req, errors.New("domain validation details"), http.StatusConflict)

	if rec.Code != http.StatusConflict {
		t.Fatalf("got status %d, want %d", rec.Code, http.StatusConflict)
	}
	if strings.Contains(rec.Body.String(), "domain validation details") {
		t.Fatalf("response leaked internal error text: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"conflict"`) {
		t.Fatalf("response has no stable error code: %s", rec.Body.String())
	}
}
