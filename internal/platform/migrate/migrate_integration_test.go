package migrate

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestApplyAndReapplyPostgres(t *testing.T) {
	pool := newMigrationTestPool(t)
	dir := t.TempDir()
	writeMigration(t, dir, "0001_create_example.sql", "CREATE TABLE example (id integer PRIMARY KEY);")

	applied, err := Apply(context.Background(), pool, dir)
	if err != nil {
		t.Fatalf("first Apply() error = %v", err)
	}
	if len(applied) != 1 || applied[0] != "0001_create_example.sql" {
		t.Fatalf("first Apply() = %v, want the migration applied once", applied)
	}

	applied, err = Apply(context.Background(), pool, dir)
	if err != nil {
		t.Fatalf("second Apply() error = %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("second Apply() = %v, want no migrations", applied)
	}

	var count int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count migration records: %v", err)
	}
	if count != 1 {
		t.Fatalf("migration records = %d, want 1", count)
	}
}

func TestApplyPostgresRollsBackFailedMigration(t *testing.T) {
	pool := newMigrationTestPool(t)
	dir := t.TempDir()
	writeMigration(t, dir, "0001_fail.sql", "CREATE TABLE should_rollback (id integer); SELECT 1 / 0;")

	if _, err := Apply(context.Background(), pool, dir); err == nil {
		t.Fatal("Apply() error = nil, want failing SQL error")
	}

	var tableExists bool
	if err := pool.QueryRow(context.Background(), `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = current_schema() AND table_name = 'should_rollback'
		)`).Scan(&tableExists); err != nil {
		t.Fatalf("check rolled-back table: %v", err)
	}
	if tableExists {
		t.Fatal("failed migration left its table behind")
	}
	var count int
	if err := pool.QueryRow(context.Background(), "SELECT count(*) FROM schema_migrations").Scan(&count); err != nil {
		t.Fatalf("count migration records: %v", err)
	}
	if count != 0 {
		t.Fatalf("migration records after rollback = %d, want 0", count)
	}
}

func TestApplyPostgresRejectsChangedAndOutOfOrderHistory(t *testing.T) {
	t.Run("checksum changed", func(t *testing.T) {
		pool := newMigrationTestPool(t)
		dir := t.TempDir()
		path := writeMigration(t, dir, "0001_first.sql", "CREATE TABLE first_table (id integer);")
		if _, err := Apply(context.Background(), pool, dir); err != nil {
			t.Fatalf("initial Apply() error = %v", err)
		}
		if err := os.WriteFile(path, []byte("CREATE TABLE changed_table (id integer);"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Apply(context.Background(), pool, dir); err == nil || !strings.Contains(err.Error(), "checksum changed") {
			t.Fatalf("Apply() error = %v, want checksum mismatch", err)
		}
	})

	t.Run("older migration introduced", func(t *testing.T) {
		pool := newMigrationTestPool(t)
		dir := t.TempDir()
		writeMigration(t, dir, "0001_first.sql", "CREATE TABLE first_table (id integer);")
		if _, err := Apply(context.Background(), pool, dir); err != nil {
			t.Fatalf("initial Apply() error = %v", err)
		}
		writeMigration(t, dir, "0002_added_late.sql", "CREATE TABLE late_table (id integer);")
		writeMigration(t, dir, "0003_third.sql", "CREATE TABLE third_table (id integer);")
		migrations, err := loadMigrations(dir)
		if err != nil {
			t.Fatalf("load test migrations: %v", err)
		}
		third := migrations[2]
		if _, err := pool.Exec(context.Background(), `
			INSERT INTO schema_migrations (version, name, checksum)
			VALUES ($1, $2, $3)`, third.version, third.name, fmt.Sprintf("%x", third.checksum)); err != nil {
			t.Fatalf("simulate later applied version: %v", err)
		}
		if _, err := Apply(context.Background(), pool, dir); err == nil || !strings.Contains(err.Error(), "older than the highest applied") {
			t.Fatalf("Apply() error = %v, want out-of-order rejection", err)
		}
	})
}

func TestApplyPostgresRejectsMissingHistoricalFile(t *testing.T) {
	pool := newMigrationTestPool(t)
	dir := t.TempDir()
	writeMigration(t, dir, "0001_first.sql", "CREATE TABLE first_table (id integer);")
	writeMigration(t, dir, "0002_second.sql", "CREATE TABLE second_table (id integer);")
	path := writeMigration(t, dir, "0003_third.sql", "CREATE TABLE third_table (id integer);")
	if _, err := Apply(context.Background(), pool, dir); err != nil {
		t.Fatalf("initial Apply() error = %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Apply(context.Background(), pool, dir); err == nil || !strings.Contains(err.Error(), "is missing") {
		t.Fatalf("Apply() error = %v, want missing-history rejection", err)
	}
}

func TestApplyPostgresSerializesConcurrentRuns(t *testing.T) {
	pool := newMigrationTestPool(t)
	dir := t.TempDir()
	writeMigration(t, dir, "0001_create_once.sql", "CREATE TABLE created_once (id integer);")

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	appliedCount := make(chan int, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			applied, err := Apply(context.Background(), pool, dir)
			if err != nil {
				errs <- err
				return
			}
			appliedCount <- len(applied)
		}()
	}
	wg.Wait()
	close(errs)
	close(appliedCount)
	for err := range errs {
		t.Errorf("concurrent Apply() error = %v", err)
	}
	appliedTotal := 0
	for count := range appliedCount {
		appliedTotal += count
	}
	if appliedTotal != 1 {
		t.Fatalf("concurrent runs applied %d migrations, want exactly one", appliedTotal)
	}
}

func newMigrationTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("MIGRATIONS_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("MIGRATIONS_TEST_DATABASE_URL is required for PostgreSQL migration integration tests")
	}
	ctx := context.Background()
	adminPool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatalf("connect to migration test PostgreSQL: %v", err)
	}

	schema := "migration_test_" + uuid.NewString()
	if _, err := adminPool.Exec(ctx, "CREATE SCHEMA "+pgx.Identifier{schema}.Sanitize()); err != nil {
		adminPool.Close()
		t.Fatalf("create isolated test schema: %v", err)
	}
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		adminPool.Close()
		t.Fatalf("parse migration test PostgreSQL config: %v", err)
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		_, _ = adminPool.Exec(ctx, "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE")
		adminPool.Close()
		t.Fatalf("create isolated test pool: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		if _, err := adminPool.Exec(ctx, "DROP SCHEMA "+pgx.Identifier{schema}.Sanitize()+" CASCADE"); err != nil {
			t.Errorf("drop isolated test schema %s: %v", schema, err)
		}
		adminPool.Close()
	})
	return pool
}
