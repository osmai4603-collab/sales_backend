package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/osmai4603-collab/sales_backend/internal/modules/catalog"
	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
	"github.com/osmai4603-collab/sales_backend/internal/modules/fulfillment"
	"github.com/osmai4603-collab/sales_backend/internal/modules/invoicing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/orders"
	"github.com/osmai4603-collab/sales_backend/internal/modules/payments"
	"github.com/osmai4603-collab/sales_backend/internal/modules/pricing"
	"github.com/osmai4603-collab/sales_backend/internal/modules/quotations"
	"github.com/osmai4603-collab/sales_backend/internal/modules/returns"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	"github.com/osmai4603-collab/sales_backend/internal/platform/money"
)

type errorResponse struct {
	Code          string `json:"code"`
	Message       string `json:"message"`
	CorrelationID string `json:"correlation_id,omitempty"`
}

func WriteError(w http.ResponseWriter, r *http.Request, err error, fallbackStatus int) {
	status, code, message := mapError(err, fallbackStatus)
	if status >= http.StatusInternalServerError {
		log.Printf("http request failed method=%s path=%s: %v", r.Method, r.URL.Path, err)
	}

	writeErrorResponse(w, r, status, code, message)
}

func WriteClientError(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	writeErrorResponse(w, r, status, code, message)
}

func writeErrorResponse(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	correlationID := w.Header().Get("X-Correlation-ID")
	if correlationID == "" {
		correlationID = r.Header.Get("X-Correlation-ID")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{
		Code:          code,
		Message:       message,
		CorrelationID: correlationID,
	})
}

func mapError(err error, fallbackStatus int) (int, string, string) {
	// Never leak database/driver internals to clients.
	var postgresError *pgconn.PgError
	var connectionError *pgconn.ConnectError
	if errors.As(err, &postgresError) || errors.As(err, &connectionError) {
		return http.StatusInternalServerError, "internal_error", "an internal error occurred"
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return http.StatusNotFound, "not_found", "resource not found"
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return http.StatusGatewayTimeout, "gateway_timeout", "the request timed out"
	}

	var networkError net.Error
	if errors.As(err, &networkError) {
		return http.StatusServiceUnavailable, "service_unavailable", "service temporarily unavailable"
	}

	if status, code, message, ok := mapDomainError(err); ok {
		return status, code, message
	}

	switch fallbackStatus {
	case http.StatusBadRequest:
		return fallbackStatus, "bad_request", "request is invalid"
	case http.StatusUnauthorized:
		return fallbackStatus, "unauthorized", "authentication is required"
	case http.StatusForbidden:
		return fallbackStatus, "forbidden", "request is not permitted"
	case http.StatusNotFound:
		return fallbackStatus, "not_found", "resource not found"
	case http.StatusConflict:
		return fallbackStatus, "conflict", "request conflicts with the current resource state"
	case http.StatusUnprocessableEntity:
		return fallbackStatus, "unprocessable_entity", "request could not be processed"
	case http.StatusRequestTimeout:
		return fallbackStatus, "request_timeout", "the request timed out"
	case http.StatusServiceUnavailable:
		return fallbackStatus, "service_unavailable", "service temporarily unavailable"
	case http.StatusGatewayTimeout:
		return fallbackStatus, "gateway_timeout", "the request timed out"
	}

	return http.StatusInternalServerError, "internal_error", "an internal error occurred"
}

// mapDomainError translates known domain/security errors into semantic HTTP
// responses. It keeps transport mapping centralized while preserving module
// isolation (modules expose sentinel errors; transport owns HTTP semantics).
func mapDomainError(err error) (status int, code, message string, ok bool) {
	switch {
	// Auth / scope
	case errors.Is(err, security.ErrUnauthorized):
		return http.StatusUnauthorized, "unauthorized", "authentication is required", true
	case errors.Is(err, security.ErrInvalidScope):
		return http.StatusForbidden, "invalid_scope", "tenant or company scope is invalid", true
	case errors.Is(err, security.ErrForbidden):
		return http.StatusForbidden, "forbidden", "request is not permitted", true
	case errors.Is(err, security.ErrSegregationOfDuty),
		errors.Is(err, orders.ErrSegregationOfDuties),
		errors.Is(err, invoicing.ErrSegregationOfDuties):
		return http.StatusForbidden, "segregation_of_duties", "request violates segregation of duties", true

	// Not found
	case errors.Is(err, customers.ErrCustomerNotFound),
		errors.Is(err, catalog.ErrItemNotFound):
		return http.StatusNotFound, "not_found", "resource not found", true

	// Conflict / invalid state transitions / business-rule conflicts
	case errors.Is(err, orders.ErrInvalidOrderTransition),
		errors.Is(err, orders.ErrOrderAlreadyInExecution),
		errors.Is(err, orders.ErrOrderNotConfirmed),
		errors.Is(err, orders.ErrOrderCannotBeClosed),
		errors.Is(err, orders.ErrInvalidApproval),
		errors.Is(err, invoicing.ErrInvoiceImmutable),
		errors.Is(err, invoicing.ErrInvalidInvoiceTotals),
		errors.Is(err, fulfillment.ErrDeliveryImmutable),
		errors.Is(err, fulfillment.ErrOrderNotConfirmed),
		errors.Is(err, returns.ErrInvalidReturnTransition),
		errors.Is(err, quotations.ErrInvalidQuotationTransition),
		errors.Is(err, quotations.ErrQuotationExpired),
		errors.Is(err, quotations.ErrQuotationAlreadyConverted):
		return http.StatusConflict, "conflict", "request conflicts with the current resource state", true
	case errors.Is(err, orders.ErrCreditBlocked):
		return http.StatusConflict, "credit_blocked", "customer credit is blocked", true
	case errors.Is(err, customers.ErrCustomerInactive),
		errors.Is(err, customers.ErrCustomerSuspended),
		errors.Is(err, customers.ErrCustomerBlocked):
		return http.StatusConflict, "customer_not_eligible", "customer is not eligible for this operation", true
	case errors.Is(err, catalog.ErrItemInUse):
		return http.StatusConflict, "conflict", "request conflicts with the current resource state", true

	// Validation / unprocessable domain input
	case errors.Is(err, orders.ErrEmptyOrInvalidOrder),
		errors.Is(err, customers.ErrValidation),
		errors.Is(err, customers.ErrBillingAddressRequired),
		errors.Is(err, catalog.ErrInvalidUnitOfMeasure),
		errors.Is(err, catalog.ErrInvalidItemType),
		errors.Is(err, catalog.ErrInvalidTaxCode),
		errors.Is(err, catalog.ErrItemNotSellable),
		errors.Is(err, pricing.ErrInvalidPricingAmount),
		errors.Is(err, money.ErrNegativeAmount),
		errors.Is(err, quotations.ErrInvalidValidityDate),
		errors.Is(err, quotations.ErrQuotationHasNoLines),
		errors.Is(err, fulfillment.ErrOverDeliveryNotAllowed),
		errors.Is(err, invoicing.ErrInvalidInvoiceLines),
		errors.Is(err, invoicing.ErrExceedsDeliveredQuantity),
		errors.Is(err, invoicing.ErrExceedsOrderedQuantity),
		errors.Is(err, invoicing.ErrMissingOriginalInvoice),
		errors.Is(err, invoicing.ErrCreditExceedsInvoice),
		errors.Is(err, invoicing.ErrInvalidNoteLines),
		errors.Is(err, payments.ErrInvalidAllocationTarget),
		errors.Is(err, payments.ErrExceedsInvoiceBalance),
		errors.Is(err, payments.ErrExceedsPaymentAmount),
		errors.Is(err, payments.ErrExceedsRefundableBalance),
		errors.Is(err, payments.ErrInvalidPaymentAmount),
		errors.Is(err, returns.ErrMissingReturnReference),
		errors.Is(err, returns.ErrExceedsReturnableQuantity):
		return http.StatusUnprocessableEntity, "unprocessable_entity", "request could not be processed", true
	default:
		return 0, "", "", false
	}
}
