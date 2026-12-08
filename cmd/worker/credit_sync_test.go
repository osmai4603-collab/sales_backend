package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/osmai4603-collab/sales_backend/internal/modules/customers"
)

func TestCreditExposureBatchBoundsConcurrencyAndDuration(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	const workerLimit = 2
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	var active atomic.Int32
	var maxActive atomic.Int32
	var started atomic.Int32
	client := &http.Client{}
	process := func(ctx context.Context, customer customers.ActiveCustomerScope) error {
		current := active.Add(1)
		defer active.Add(-1)
		started.Add(1)
		for previous := maxActive.Load(); current > previous; previous = maxActive.Load() {
			if maxActive.CompareAndSwap(previous, current) {
				break
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/"+customer.CustomerRef, nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if resp != nil {
			resp.Body.Close()
		}
		return err
	}

	scopes := make([]customers.ActiveCustomerScope, 12)
	for i := range scopes {
		scopes[i].CustomerRef = string(rune('a' + i))
	}
	startedAt := time.Now()
	err := processCreditExposureBatch(ctx, scopes, workerLimit, process)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("batch error = %v, want deadline exceeded", err)
	}
	if got := maxActive.Load(); got > workerLimit {
		t.Fatalf("maximum concurrent requests = %d, want at most %d", got, workerLimit)
	}
	if got := started.Load(); got != workerLimit {
		t.Fatalf("started %d requests before deadline, want %d", got, workerLimit)
	}
	if elapsed := time.Since(startedAt); elapsed >= time.Second {
		t.Fatalf("batch ran for %s past its total deadline", elapsed)
	}
}
