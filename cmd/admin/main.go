package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/osmai4603-collab/sales_backend/internal/modules/integration"
	"github.com/osmai4603-collab/sales_backend/internal/platform/db"
	"github.com/osmai4603-collab/sales_backend/internal/platform/migrate"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "migrate":
		if err := runMigrations(context.Background(), "migrations"); err != nil {
			log.Fatal(err)
		}
	case "reconcile":
		count, err := runReconciliation(context.Background())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("reconciliation replay queued: %d\n", count)
	case "dlq-replay":
		count, err := runDLQReplay(context.Background())
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("DLQ replay queued: %d\n", count)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println("usage: admin <migrate|reconcile|dlq-replay>")
}

func runMigrations(ctx context.Context, migrationsDir string) error {
	return migrate.Run(ctx, os.Getenv("DATABASE_URL"), migrationsDir, os.Stdout)
}

func runReconciliation(ctx context.Context) (int64, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return 0, fmt.Errorf("DATABASE_URL is required")
	}
	pool, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		return 0, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	count, err := integration.Reconcile(ctx, pool)
	if err != nil {
		return 0, fmt.Errorf("queue reconciliation replay: %w", err)
	}
	return count, nil
}

func runDLQReplay(ctx context.Context) (int64, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return 0, fmt.Errorf("DATABASE_URL is required")
	}
	pool, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		return 0, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	count, err := integration.ReplayDLQ(ctx, pool)
	if err != nil {
		return 0, fmt.Errorf("queue DLQ replay: %w", err)
	}
	return count, nil
}
