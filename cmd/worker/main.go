package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	accountingintegration "github.com/osmai4603-collab/sales_backend/internal/modules/integration"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/reconciler"
	"github.com/osmai4603-collab/sales_backend/internal/modules/sales_reporting"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/server"
)

const defaultShutdownTimeout = 30 * time.Second

type outboxEvent = accountingintegration.OutboxEvent

func mapOutboxEvent(event outboxEvent) (accountingintegration.InboundWireEvent, error) {
	return accountingintegration.MapOutboxEvent(event)
}

func classifyPublisherStatus(status int) string {
	return accountingintegration.ClassifyPublisherStatus(status)
}

func isKnownAccountingStatus(status string) bool {
	return accountingintegration.IsKnownAccountingStatus(status)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	databaseURL := os.Getenv("DATABASE_URL")
	integrationURL := os.Getenv("ACCOUNTANT_INTEGRATION_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if integrationURL == "" {
		log.Fatal("ACCOUNTANT_INTEGRATION_URL is required")
	}
	database, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	pool := database.Raw()

	maxAttempts := 8
	if raw := os.Getenv("INTEGRATION_MAX_ATTEMPTS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			maxAttempts = parsed
		}
	}
	shutdownTimeout := durationFromEnv("WORKER_SHUTDOWN_TIMEOUT", defaultShutdownTimeout)
	healthAddr := os.Getenv("WORKER_HEALTH_ADDR")

	log.Println("worker started")
	completed := runWorker(ctx, shutdownTimeout, func(wg *sync.WaitGroup) {
		reconciler.Run(ctx, pool, reconciler.Config{
			BaseURL:     integrationURL,
			MaxAttempts: maxAttempts,
		}, wg)

		wg.Add(2)
		go func() {
			defer wg.Done()
			sales_reporting.RunProjectionWorker(ctx, database)
		}()
		go func() {
			defer wg.Done()
			creditSyncLoop(ctx, pool, integrationURL)
		}()

		if healthAddr != "" {
			healthServer := server.New(server.Config{
				Addr:              healthAddr,
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       10 * time.Second,
				WriteTimeout:      10 * time.Second,
				IdleTimeout:       30 * time.Second,
				ShutdownTimeout:   shutdownTimeout,
			}, database.Ping)
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := healthServer.Run(ctx); err != nil && ctx.Err() == nil {
					log.Printf("worker health server: %v", err)
				}
			}()
		}
	})
	if !completed {
		log.Printf("worker shutdown exceeded %s; abandoning in-flight loops", shutdownTimeout)
	}
	log.Println("worker stopped")
}

func durationFromEnv(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		log.Printf("invalid %s value %q; using %s", key, raw, fallback)
		return fallback
	}
	return parsed
}
