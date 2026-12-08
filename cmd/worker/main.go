package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	accountingintegration "github.com/osmai4603-collab/sales_backend/internal/modules/integration"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration/reconciler"
	"github.com/osmai4603-collab/sales_backend/internal/modules/sales_reporting"
)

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
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	maxAttempts := 8
	if raw := os.Getenv("INTEGRATION_MAX_ATTEMPTS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			maxAttempts = parsed
		}
	}

	log.Println("worker started")
	reconciler.Run(ctx, pool, reconciler.Config{
		BaseURL:     integrationURL,
		MaxAttempts: maxAttempts,
	})
	go sales_reporting.RunProjectionWorker(ctx, pool)
	go creditSyncLoop(ctx, pool, integrationURL)
	<-ctx.Done()
	log.Println("worker stopped")
}
