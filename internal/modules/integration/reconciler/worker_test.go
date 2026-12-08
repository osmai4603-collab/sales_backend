package reconciler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPublishBatchTimeoutBoundsSlowHTTPRequests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	started := time.Now()
	published := 0
	err := processClaimedEvents(ctx, []OutboxEvent{{}, {}, {}}, func(eventCtx context.Context, _ OutboxEvent) {
		published++
		req, err := http.NewRequestWithContext(eventCtx, http.MethodPost, server.URL, nil)
		if err != nil {
			t.Errorf("create request: %v", err)
			return
		}
		response, err := http.DefaultClient.Do(req)
		if response != nil {
			response.Body.Close()
		}
		if err != nil && !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("unexpected HTTP error: %v", err)
		}
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("batch error = %v, want deadline exceeded", err)
	}
	if published != 1 {
		t.Fatalf("processed %d requests after timeout; want only the first", published)
	}
	if elapsed := time.Since(started); elapsed >= time.Second {
		t.Fatalf("slow batch ran for %s past its deadline", elapsed)
	}
}

func TestPublisherBatchFitsInsideLease(t *testing.T) {
	if time.Duration(publishBatchSize)*publisherRequestTimeout >= publishBatchTimeout {
		t.Fatalf("worst-case HTTP time %s does not fit batch timeout %s",
			time.Duration(publishBatchSize)*publisherRequestTimeout, publishBatchTimeout)
	}
	if publishBatchTimeout >= publishLease {
		t.Fatalf("batch timeout %s must be shorter than lease %s", publishBatchTimeout, publishLease)
	}
}
