package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
)

type acceptedEvent struct {
	Status           string `json:"status"`
	AccountingStatus string `json:"accounting_status"`
	PostingReference string `json:"posting_reference"`
}

func main() {
	addr := envOr("MOCK_ACCOUNTANT_ADDR", ":8081")
	var mu sync.RWMutex
	events := map[string]acceptedEvent{}
	idempotencyKeys := map[string]string{}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/inbound/sales/events", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		key := r.Header.Get("Idempotency-Key")
		sourceEventID, _ := body["source_event_id"].(string)
		mu.Lock()
		if existing, ok := idempotencyKeys[key]; ok {
			mu.Unlock()
			writeJSON(w, http.StatusOK, map[string]any{"event_id": existing, "status": "POSTED"})
			return
		}
		eventID := uuid.NewString()
		idempotencyKeys[key] = eventID
		events[sourceEventID] = acceptedEvent{Status: "POSTED", AccountingStatus: "POSTED", PostingReference: "MOCK-" + eventID}
		mu.Unlock()
		writeJSON(w, http.StatusAccepted, map[string]any{"event_id": eventID, "status": "POSTED"})
	})
	mux.HandleFunc("GET /v1/inbound/sales/events/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		mu.RLock()
		event, ok := events[id]
		mu.RUnlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, event)
	})
	mux.HandleFunc("GET /v1/outbound/customers/{customerRef}/exposure", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"tenant_id":           r.Header.Get("X-Tenant-ID"),
			"company_id":          r.Header.Get("X-Company-ID"),
			"customer_ref":        r.PathValue("customerRef"),
			"currency":            "USD",
			"open_ar_balance":     "0",
			"overdue_amount":      "0",
			"oldest_overdue_days": 0,
			"as_of":               time.Now().UTC(),
			"source_sequence":     1,
		})
	})

	log.Printf("mock accountant listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
