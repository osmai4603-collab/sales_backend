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
