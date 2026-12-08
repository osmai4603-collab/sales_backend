package main

import (
	"context"
	"sync"
	"time"
)

// runWorker starts the worker loops through start, waits for context
// cancellation, then waits for every loop to finish before returning. The wait
// is bounded by shutdownTimeout; the boolean result reports whether all loops
// completed before the timeout expired.
func runWorker(ctx context.Context, shutdownTimeout time.Duration, start func(*sync.WaitGroup)) bool {
	var wg sync.WaitGroup
	start(&wg)
	<-ctx.Done()
	return waitForCompletion(&wg, shutdownTimeout)
}

func waitForCompletion(wg *sync.WaitGroup, timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	if timeout <= 0 {
		<-done
		return true
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}
