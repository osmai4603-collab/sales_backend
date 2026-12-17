package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/osmai4603-collab/sales_backend/internal/modules/integration"
	"github.com/osmai4603-collab/sales_backend/internal/modules/security"
	securitypostgres "github.com/osmai4603-collab/sales_backend/internal/modules/security/postgres"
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
	case "bootstrap-admin":
		tenantID, companyID, userID, username, password, err := parseBootstrapAdminArgs(os.Args[2:])
		if err != nil {
			log.Fatal(err)
		}
		created, err := runBootstrapAdmin(context.Background(), tenantID, companyID, userID, username, password)
		if err != nil {
			log.Fatal(err)
		}
		if created {
			fmt.Printf("system administrator bootstrapped: tenant=%s company=%s user=%s username=%s\n", tenantID, companyID, userID, username)
		} else {
			fmt.Printf("system administrator already assigned: tenant=%s company=%s user=%s username=%s\n", tenantID, companyID, userID, username)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println("usage: admin <migrate|reconcile|dlq-replay|bootstrap-admin>")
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

func parseBootstrapAdminArgs(args []string) (tenantID, companyID, userID uuid.UUID, username, password string, err error) {
	fs := flag.NewFlagSet("bootstrap-admin", flag.ContinueOnError)
	tenantFlag := fs.String("tenant", os.Getenv("BOOTSTRAP_TENANT_ID"), "tenant UUID")
	companyFlag := fs.String("company", os.Getenv("BOOTSTRAP_COMPANY_ID"), "company UUID")
	userFlag := fs.String("user", os.Getenv("BOOTSTRAP_USER_ID"), "admin user UUID")
	usernameFlag := fs.String("username", envOr("BOOTSTRAP_ADMIN_USERNAME", "admin"), "admin username")
	passwordFlag := fs.String("password", os.Getenv("BOOTSTRAP_ADMIN_PASSWORD"), "admin password")
	if err := fs.Parse(args); err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, "", "", err
	}
	tenantID, err = uuid.Parse(*tenantFlag)
	if err != nil || tenantID == uuid.Nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, "", "", fmt.Errorf("valid --tenant UUID is required")
	}
	companyID, err = uuid.Parse(*companyFlag)
	if err != nil || companyID == uuid.Nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, "", "", fmt.Errorf("valid --company UUID is required")
	}
	userID, err = uuid.Parse(*userFlag)
	if err != nil || userID == uuid.Nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, "", "", fmt.Errorf("valid --user UUID is required")
	}
	username = strings.TrimSpace(*usernameFlag)
	if username == "" {
		return uuid.Nil, uuid.Nil, uuid.Nil, "", "", fmt.Errorf("--username is required")
	}
	password = *passwordFlag
	if strings.TrimSpace(password) == "" {
		return uuid.Nil, uuid.Nil, uuid.Nil, "", "", fmt.Errorf("--password (or BOOTSTRAP_ADMIN_PASSWORD) is required")
	}
	return tenantID, companyID, userID, username, password, nil
}

func runBootstrapAdmin(ctx context.Context, tenantID, companyID, userID uuid.UUID, username, plaintextPassword string) (bool, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return false, fmt.Errorf("DATABASE_URL is required")
	}
	pool, err := db.NewPool(ctx, databaseURL)
	if err != nil {
		return false, fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	passwordHash, err := security.HashPassword(plaintextPassword)
	if err != nil {
		return false, fmt.Errorf("hash admin password: %w", err)
	}
	return securitypostgres.BootstrapAdmin(ctx, pool.Raw(), tenantID, companyID, userID, username, passwordHash)
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
