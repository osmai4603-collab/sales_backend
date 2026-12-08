package main

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerShutdownWaitsForInFlightLoops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var finished atomic.Bool
	returned := make(chan struct{})

	go func() {
		runWorker(ctx, 2*time.Second, func(wg *sync.WaitGroup) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-ctx.Done()
				time.Sleep(120 * time.Millisecond)
				finished.Store(true)
			}()
		})
		close(returned)
	}()

	time.Sleep(20 * time.Millisecond)
	started := time.Now()
	cancel()

	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("worker did not shut down after context cancellation")
	}
	if !finished.Load() {
		t.Fatal("worker returned before the in-flight loop completed")
	}
	if elapsed := time.Since(started); elapsed < 100*time.Millisecond {
		t.Fatalf("worker returned after %v; want it to wait for the in-flight loop", elapsed)
	}
}

func TestWorkerShutdownHonorsTimeout(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	release := make(chan struct{})
	result := make(chan bool, 1)

	go func() {
		result <- runWorker(ctx, 50*time.Millisecond, func(wg *sync.WaitGroup) {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-release
			}()
		})
	}()

	cancel()
	select {
	case completed := <-result:
		if completed {
			t.Fatal("worker reported completion while a loop was still running")
		}
	case <-time.After(time.Second):
		t.Fatal("worker did not honor the shutdown timeout")
	}
	close(release)
}
