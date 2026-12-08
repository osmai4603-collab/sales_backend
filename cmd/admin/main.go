package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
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
		fmt.Println("migrations applied")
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
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil {
		return fmt.Errorf("find migrations: %w", err)
	}
	sort.Strings(files)
	if len(files) == 0 {
		return fmt.Errorf("no migrations found in %s", migrationsDir)
	}
	for _, file := range files {
		sqlText, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", file, err)
		}
		if _, err := pool.Exec(ctx, string(sqlText)); err != nil {
			return fmt.Errorf("apply migration %s: %w", file, err)
		}
		fmt.Printf("applied %s\n", file)
	}
	return nil
}

func runReconciliation(ctx context.Context) (int64, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return 0, fmt.Errorf("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return 0, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	tag, err := pool.Exec(ctx, `
		UPDATE integration_outbox
		SET status='PUBLISH_RETRY_WAIT', next_attempt_at=NOW()
		WHERE status='RECONCILIATION_REQUIRED'`)
	if err != nil {
		return 0, fmt.Errorf("queue reconciliation replay: %w", err)
	}
	_, _ = pool.Exec(ctx, `
		UPDATE accounting_references
		SET accounting_status='RETRY_WAIT', last_sync_at=NOW()
		WHERE accounting_status='RECONCILIATION_REQUIRED'`)
	return tag.RowsAffected(), nil
}

func runDLQReplay(ctx context.Context) (int64, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return 0, fmt.Errorf("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return 0, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	tag, err := pool.Exec(ctx, `
		UPDATE integration_outbox
		SET status='PUBLISH_RETRY_WAIT', attempt_count=0, next_attempt_at=NOW()
		WHERE status='DLQ'`)
	if err != nil {
		return 0, fmt.Errorf("queue DLQ replay: %w", err)
	}
	return tag.RowsAffected(), nil
}
