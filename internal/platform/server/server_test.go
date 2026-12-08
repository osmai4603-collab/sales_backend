package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRunWaitsForDrainDelayBeforeShutdown(t *testing.T) {
	reservation, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := reservation.Addr().String()
	if err := reservation.Close(); err != nil {
		t.Fatal(err)
	}

	const drainDelay = 120 * time.Millisecond
	s := New(Config{
		Addr:            addr,
		DrainDelay:      drainDelay,
		ShutdownTimeout: time.Second,
	}, nil)
	ctx, cancel := context.WithCancel(context.Background())
	runResult := make(chan error, 1)
	go func() {
		runResult <- s.Run(ctx)
	}()

	client := &http.Client{Timeout: 100 * time.Millisecond}
	deadline := time.Now().Add(time.Second)
	for {
		resp, err := client.Get("http://" + addr + "/readyz")
		if err == nil {
			resp.Body.Close()
			break
		}
		if time.Now().After(deadline) {
			cancel()
			t.Fatalf("server did not start listening: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}

	cancel()
	shutdownStarted := time.Now()
	select {
	case err := <-runResult:
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not finish shutting down")
	}

	if elapsed := time.Since(shutdownStarted); elapsed < drainDelay-20*time.Millisecond {
		t.Errorf("Run returned after %v; want it to wait at least %v", elapsed, drainDelay-20*time.Millisecond)
	}
}

func TestProtectedMiddlewareLeavesHealthRoutesPublic(t *testing.T) {
	middleware := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		})
	}
	s := New(Config{}, nil, middleware)

	for _, path := range []string{"/healthz", "/readyz"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		s.httpServer.Handler.ServeHTTP(rec, req)
		if rec.Code == http.StatusUnauthorized {
			t.Fatalf("health route %s was protected", path)
		}
	}

	for _, path := range []string{"/protected", "/metrics"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		s.httpServer.Handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("protected route %s: got status %d", path, rec.Code)
		}
	}
}
