package observability

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

var httpRequests atomic.Uint64
var httpErrors atomic.Uint64

type FieldMap map[string]any

type TenantExtractor func(*http.Request) (tenantID, companyID string, ok bool)

func StructuredLog(event string, fields FieldMap) {
	record := FieldMap{"event": event, "timestamp": time.Now().UTC().Format(time.RFC3339Nano)}
	for key, value := range fields {
		record[key] = value
	}
	if encoded, err := json.Marshal(record); err == nil {
		log.Printf("%s", encoded)
	}
}

func CorrelationMiddleware(next http.Handler) http.Handler {
	return correlationMiddleware(next, nil)
}

func CorrelationMiddlewareWithTenantExtractor(extract TenantExtractor) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return correlationMiddleware(next, extract)
	}
}

func correlationMiddleware(next http.Handler, extract TenantExtractor) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		correlationID := strings.TrimSpace(r.Header.Get("X-Correlation-ID"))
		if correlationID == "" {
			correlationID = uuid.NewString()
		}
		w.Header().Set("X-Correlation-ID", correlationID)

		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		duration := time.Since(start)
		httpRequests.Add(1)
		if recorder.status >= 400 {
			httpErrors.Add(1)
		}

		fields := FieldMap{
			"correlation_id": correlationID,
			"method":         r.Method,
			"path":           r.URL.Path,
			"status":         recorder.status,
			"duration_ms":    duration.Milliseconds(),
		}
		if extract != nil {
			tenantID, companyID, ok := extract(r)
			if ok {
				fields["tenant_id"] = tenantID
				fields["company_id"] = companyID
				fields["event_id"] = correlationID
			}
		}
		StructuredLog("http_request", fields)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

type Metrics struct {
	PendingOutbox        int64
	DLQOutbox            int64
	OutboxLagSeconds     int64
	ReconciliationNeeded int64
}

func WritePrometheus(w http.ResponseWriter, metrics Metrics) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	_, _ = w.Write([]byte("# HELP sales_outbox_pending_count Number of integration outbox events awaiting delivery.\n"))
	_, _ = w.Write([]byte("# TYPE sales_outbox_pending_count gauge\n"))
	_, _ = w.Write([]byte("sales_outbox_pending_count " + strconv.FormatInt(metrics.PendingOutbox, 10) + "\n"))
	_, _ = w.Write([]byte("# HELP sales_outbox_dlq_count Number of integration outbox events in the DLQ.\n"))
	_, _ = w.Write([]byte("# TYPE sales_outbox_dlq_count gauge\n"))
	_, _ = w.Write([]byte("sales_outbox_dlq_count " + strconv.FormatInt(metrics.DLQOutbox, 10) + "\n"))
	_, _ = w.Write([]byte("# HELP sales_outbox_lag_seconds Maximum age of pending integration outbox events.\n"))
	_, _ = w.Write([]byte("# TYPE sales_outbox_lag_seconds gauge\n"))
	_, _ = w.Write([]byte("sales_outbox_lag_seconds " + strconv.FormatInt(metrics.OutboxLagSeconds, 10) + "\n"))
	_, _ = w.Write([]byte("# HELP sales_accounting_reconciliation_required_count Number of accounting references requiring reconciliation.\n"))
	_, _ = w.Write([]byte("# TYPE sales_accounting_reconciliation_required_count gauge\n"))
	_, _ = w.Write([]byte("sales_accounting_reconciliation_required_count " + strconv.FormatInt(metrics.ReconciliationNeeded, 10) + "\n"))
	_, _ = w.Write([]byte("# HELP sales_api_requests_total Total HTTP requests handled by the API.\n"))
	_, _ = w.Write([]byte("# TYPE sales_api_requests_total counter\n"))
	_, _ = w.Write([]byte("sales_api_requests_total " + strconv.FormatUint(httpRequests.Load(), 10) + "\n"))
	_, _ = w.Write([]byte("# HELP sales_api_error_count Total HTTP 4xx and 5xx responses.\n"))
	_, _ = w.Write([]byte("# TYPE sales_api_error_count counter\n"))
	_, _ = w.Write([]byte("sales_api_error_count " + strconv.FormatUint(httpErrors.Load(), 10) + "\n"))
}
