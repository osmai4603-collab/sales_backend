package observability

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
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

const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiDim    = "\x1b[2m"
	ansiRed    = "\x1b[31m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
	ansiBlue   = "\x1b[34m"
	ansiCyan   = "\x1b[36m"
	ansiGray   = "\x1b[90m"
)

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

// RequestLogger logs every incoming request and its response to the terminal.
// It applies to all routes (including public/health endpoints).
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		correlationID := strings.TrimSpace(r.Header.Get("X-Correlation-ID"))
		if correlationID == "" {
			correlationID = uuid.NewString()
		}
		w.Header().Set("X-Correlation-ID", correlationID)
		r.Header.Set("X-Correlation-ID", correlationID)

		logPretty("REQUEST", colorForMethod(r.Method), FieldMap{
			"correlation_id": correlationID,
			"method":         r.Method,
			"path":           r.URL.Path,
			"query":          r.URL.RawQuery,
			"remote_addr":    r.RemoteAddr,
			"host":           r.Host,
			"user_agent":     r.UserAgent(),
			"content_type":   r.Header.Get("Content-Type"),
			"content_length": r.ContentLength,
		})

		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)

		status := recorder.status
		fields := FieldMap{
			"correlation_id": correlationID,
			"method":         r.Method,
			"path":           r.URL.Path,
			"status":         status,
			"status_text":    http.StatusText(status),
			"duration_ms":    time.Since(start).Milliseconds(),
			"bytes_written":  recorder.bytes,
		}
		if status >= 400 {
			if reason := extractErrorReason(recorder.body.Bytes()); reason != "" {
				fields["error"] = reason
			}
		}
		logPretty("RESPONSE", colorForStatus(status), fields)
	})
}

func extractErrorReason(body []byte) string {
	b := strings.TrimSpace(string(body))
	if b == "" {
		return ""
	}
	var obj map[string]any
	if err := json.Unmarshal(body, &obj); err == nil {
		msg, _ := obj["message"].(string)
		code, _ := obj["code"].(string)
		switch {
		case code != "" && msg != "":
			return code + ": " + msg
		case msg != "":
			return msg
		case code != "":
			return code
		}
	}
	// Plain-text errors (e.g. http.Error) end with a newline.
	return b
}

func logPretty(kind, color string, fields FieldMap) {
	ts := time.Now().UTC().Format("2006-01-02 15:04:05.000Z")
	method, _ := fields["method"].(string)
	path, _ := fields["path"].(string)

	headline := fmt.Sprintf("%s %s", method, path)
	switch kind {
	case "REQUEST":
		headline = fmt.Sprintf("%s--> INCOMING REQUEST%s  %s%s%s", ansiBold+color, ansiReset, ansiBold, headline, ansiReset)
	case "RESPONSE":
		status, _ := fields["status"].(int)
		statusText, _ := fields["status_text"].(string)
		headline = fmt.Sprintf("%s<-- OUTGOING RESPONSE%s %s%s %d %s%s %s|%s %sms %s|%s %sB  %s%s%s",
			ansiBold+color, ansiReset,
			ansiBold+color, method, status, statusText, ansiReset,
			ansiDim, ansiReset, fmt.Sprint(fields["duration_ms"]),
			ansiDim, ansiReset, fmt.Sprint(fields["bytes_written"]),
			ansiBold, path, ansiReset,
		)
	default:
		headline = fmt.Sprintf("%s%s%s  %s", ansiBold+color, kind, ansiReset, headline)
	}

	keys := make([]string, 0, len(fields))
	for k := range fields {
		if kind == "REQUEST" && (k == "method" || k == "path") {
			continue
		}
		if kind == "RESPONSE" && (k == "method" || k == "path" || k == "status" || k == "status_text" || k == "duration_ms" || k == "bytes_written") {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	fmt.Fprintf(&b, "\n%s%s[%s]%s %s\n", ansiDim, ansiGray, ts, ansiReset, headline)
	for _, k := range keys {
		val := formatValue(fields[k])
		valueColor := ""
		reset := ""
		if k == "error" {
			valueColor = ansiBold + ansiRed
			reset = ansiReset
		}
		fmt.Fprintf(&b, "  %s%s%-14s%s %s%s%s\n", ansiDim, ansiGray, k+":", ansiReset, valueColor, val, reset)
	}
	fmt.Fprintf(&b, "%s%s------------------------------------------------------------%s", ansiDim, ansiGray, ansiReset)
	log.Print(b.String())
}

func formatValue(v any) string {
	switch x := v.(type) {
	case string:
		return x
	default:
		return fmt.Sprint(x)
	}
}

func colorForMethod(method string) string {
	switch strings.ToUpper(method) {
	case http.MethodGet:
		return ansiCyan
	case http.MethodPost:
		return ansiGreen
	case http.MethodPut, http.MethodPatch:
		return ansiYellow
	case http.MethodDelete:
		return ansiRed
	default:
		return ansiBlue
	}
}

func colorForStatus(status int) string {
	switch {
	case status >= 500:
		return ansiRed
	case status >= 400:
		return ansiYellow
	case status >= 300:
		return ansiCyan
	case status >= 200:
		return ansiGreen
	default:
		return ansiBlue
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
	bytes  int
	body   bytes.Buffer
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(p []byte) (int, error) {
	n, err := r.ResponseWriter.Write(p)
	r.bytes += n
	if r.status >= 400 {
		const maxCapture = 4096
		if r.body.Len() < maxCapture {
			remain := maxCapture - r.body.Len()
			if len(p) < remain {
				remain = len(p)
			}
			_, _ = r.body.Write(p[:remain])
		}
	}
	return n, err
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
