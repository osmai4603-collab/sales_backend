package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments"
	"github.com/osmai4603-collab/sales_backend/internal/modules/quotations"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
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

func TestMapError_DomainAndSecurityMappings(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		fallback   int
		wantStatus int
		wantCode   string
	}{
		{name: "unauthorized", err: security.ErrUnauthorized, fallback: http.StatusInternalServerError, wantStatus: http.StatusUnauthorized, wantCode: "unauthorized"},
		{name: "forbidden", err: security.ErrForbidden, fallback: http.StatusInternalServerError, wantStatus: http.StatusForbidden, wantCode: "forbidden"},
		{name: "invalid scope", err: security.ErrInvalidScope, fallback: http.StatusInternalServerError, wantStatus: http.StatusForbidden, wantCode: "invalid_scope"},
		{name: "sod security", err: security.ErrSegregationOfDuty, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusForbidden, wantCode: "segregation_of_duties"},
		{name: "sod orders", err: orders.ErrSegregationOfDuties, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusForbidden, wantCode: "segregation_of_duties"},
		{name: "sod invoicing", err: invoicing.ErrSegregationOfDuties, fallback: http.StatusConflict, wantStatus: http.StatusForbidden, wantCode: "segregation_of_duties"},

		{name: "customer not found", err: customers.ErrCustomerNotFound, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusNotFound, wantCode: "not_found"},
		{name: "wrapped customer not found", err: fmt.Errorf("customer lookup failed: %w", customers.ErrCustomerNotFound), fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusNotFound, wantCode: "not_found"},
		{name: "catalog not found", err: catalog.ErrItemNotFound, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusNotFound, wantCode: "not_found"},
		{name: "pgx no rows", err: pgx.ErrNoRows, fallback: http.StatusInternalServerError, wantStatus: http.StatusNotFound, wantCode: "not_found"},

		{name: "invalid order transition", err: orders.ErrInvalidOrderTransition, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "order already in execution", err: orders.ErrOrderAlreadyInExecution, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "credit blocked", err: orders.ErrCreditBlocked, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "credit_blocked"},
		{name: "invoice immutable", err: invoicing.ErrInvoiceImmutable, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "quotation expired", err: quotations.ErrQuotationExpired, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "return invalid transition", err: returns.ErrInvalidReturnTransition, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "delivery immutable", err: fulfillment.ErrDeliveryImmutable, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "order not confirmed", err: orders.ErrOrderNotConfirmed, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "order cannot be closed", err: orders.ErrOrderCannotBeClosed, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "invalid approval", err: orders.ErrInvalidApproval, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "customer inactive", err: customers.ErrCustomerInactive, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "customer_not_eligible"},
		{name: "customer suspended", err: customers.ErrCustomerSuspended, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "customer_not_eligible"},
		{name: "customer blocked", err: customers.ErrCustomerBlocked, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "customer_not_eligible"},
		{name: "catalog item in use", err: catalog.ErrItemInUse, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},

		{name: "order validation", err: orders.ErrEmptyOrInvalidOrder, fallback: http.StatusConflict, wantStatus: http.StatusUnprocessableEntity, wantCode: "unprocessable_entity"},
		{name: "customer validation", err: customers.ErrValidation, fallback: http.StatusConflict, wantStatus: http.StatusUnprocessableEntity, wantCode: "unprocessable_entity"},
		{name: "pricing validation", err: invoicing.ErrInvalidInvoiceLines, fallback: http.StatusConflict, wantStatus: http.StatusUnprocessableEntity, wantCode: "unprocessable_entity"},
		{name: "payment invalid amount", err: payments.ErrInvalidPaymentAmount, fallback: http.StatusConflict, wantStatus: http.StatusUnprocessableEntity, wantCode: "unprocessable_entity"},
		{name: "catalog invalid uom", err: catalog.ErrInvalidUnitOfMeasure, fallback: http.StatusBadRequest, wantStatus: http.StatusUnprocessableEntity, wantCode: "unprocessable_entity"},
		{name: "catalog item not sellable", err: catalog.ErrItemNotSellable, fallback: http.StatusConflict, wantStatus: http.StatusUnprocessableEntity, wantCode: "unprocessable_entity"},
		{name: "catalog invalid item type", err: catalog.ErrInvalidItemType, fallback: http.StatusConflict, wantStatus: http.StatusUnprocessableEntity, wantCode: "unprocessable_entity"},
		{name: "catalog invalid tax code", err: catalog.ErrInvalidTaxCode, fallback: http.StatusConflict, wantStatus: http.StatusUnprocessableEntity, wantCode: "unprocessable_entity"},

		{name: "deadline exceeded", err: context.DeadlineExceeded, fallback: http.StatusInternalServerError, wantStatus: http.StatusGatewayTimeout, wantCode: "gateway_timeout"},
		{name: "network error", err: &net.DNSError{IsTimeout: true}, fallback: http.StatusInternalServerError, wantStatus: http.StatusServiceUnavailable, wantCode: "service_unavailable"},

		{name: "unknown fallback bad request", err: errors.New("boom"), fallback: http.StatusBadRequest, wantStatus: http.StatusBadRequest, wantCode: "bad_request"},
		{name: "unknown fallback request timeout", err: errors.New("boom"), fallback: http.StatusRequestTimeout, wantStatus: http.StatusRequestTimeout, wantCode: "request_timeout"},
		{name: "unknown fallback service unavailable", err: errors.New("boom"), fallback: http.StatusServiceUnavailable, wantStatus: http.StatusServiceUnavailable, wantCode: "service_unavailable"},
		{name: "unknown fallback gateway timeout", err: errors.New("boom"), fallback: http.StatusGatewayTimeout, wantStatus: http.StatusGatewayTimeout, wantCode: "gateway_timeout"},
		{name: "unknown fallback default", err: errors.New("boom"), fallback: 0, wantStatus: http.StatusInternalServerError, wantCode: "internal_error"},
	}
	openAPI := readOpenAPIErrorContract(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, code, _ := mapError(tt.err, tt.fallback)
			if status != tt.wantStatus || code != tt.wantCode {
				t.Fatalf("mapError() = (%d,%s), want (%d,%s)", status, code, tt.wantStatus, tt.wantCode)
			}
			if !strings.Contains(openAPI.errorCodes, "\n            - "+code+"\n") {
				t.Errorf("OpenAPI Error.code enum does not include %q", code)
			}
			if !strings.Contains(openAPI.responses, "\n    '"+fmt.Sprint(status)+"':") {
				t.Errorf("OpenAPI components.responses does not define HTTP %d", status)
			} else if !strings.Contains(openAPI.responseDescription(status), code) {
				t.Errorf("OpenAPI HTTP %d response does not document code %q", status, code)
			}
		})
	}
}

type openAPIErrorContract struct {
	errorCodes string
	responses  string
}

func readOpenAPIErrorContract(t *testing.T) openAPIErrorContract {
	t.Helper()

	contract, err := os.ReadFile("../../../docs/openapi/v1/openapi.yaml")
	if err != nil {
		t.Fatalf("read OpenAPI contract: %v", err)
	}
	contents := string(contract)
	schemaStart := strings.Index(contents, "    Error:\n")
	responsesStart := strings.Index(contents, "\n  responses:\n")
	pathsStart := strings.Index(contents, "\npaths:\n")
	if schemaStart < 0 || responsesStart < 0 || pathsStart < 0 || responsesStart >= pathsStart {
		t.Fatal("OpenAPI error schema or reusable responses section is missing")
	}
	errorCodes := contents[schemaStart:responsesStart]
	responses := contents[responsesStart:pathsStart]
	operationCount := strings.Count(contents, "\n    get:\n") +
		strings.Count(contents, "\n    post:\n") +
		strings.Count(contents, "\n    patch:\n")
	if operationCount == 0 || strings.Count(contents, "default: {$ref: '#/components/responses/DomainError'}") != operationCount {
		t.Fatal("every OpenAPI operation must reference the common domain error response")
	}
	return openAPIErrorContract{errorCodes: errorCodes, responses: responses}
}

func (c openAPIErrorContract) responseDescription(status int) string {
	marker := "\n    '" + fmt.Sprint(status) + "':"
	start := strings.Index(c.responses, marker)
	if start < 0 {
		return ""
	}
	start += len(marker)
	end := strings.Index(c.responses[start:], "\n    '")
	if end < 0 {
		end = len(c.responses) - start
	}
	return c.responses[start : start+end]
}

func TestWriteError_MapsDomainErrorOverFallback(t *testing.T) {
	// Handler may pass a generic fallback (e.g. 422) but domain error is semantically 403/404/409.
	cases := []struct {
		name       string
		err        error
		fallback   int
		wantStatus int
		wantCode   string
	}{
		{name: "sod beats fallback", err: orders.ErrSegregationOfDuties, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusForbidden, wantCode: "segregation_of_duties"},
		{name: "not found beats fallback", err: customers.ErrCustomerNotFound, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusNotFound, wantCode: "not_found"},
		{name: "conflict beats fallback", err: orders.ErrInvalidOrderTransition, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "conflict"},
		{name: "credit blocked beats fallback", err: orders.ErrCreditBlocked, fallback: http.StatusUnprocessableEntity, wantStatus: http.StatusConflict, wantCode: "credit_blocked"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/orders", nil)
			rec := httptest.NewRecorder()
			WriteError(rec, req, tc.err, tc.fallback)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status=%d want=%d body=%s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), `"code":"`+tc.wantCode+`"`) {
				t.Fatalf("body missing code %q: %s", tc.wantCode, rec.Body.String())
			}
		})
	}
}
