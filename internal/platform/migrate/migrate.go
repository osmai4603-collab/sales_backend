package migrate

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	advisoryLockNamespace int32 = 1396782149
	advisoryLockKey       int32 = 1296652114
)

var migrationFilename = regexp.MustCompile(`^([0-9]{4,})_[a-z0-9][a-z0-9_-]*\.sql$`)

type migration struct {
	version  int64
	name     string
	sql      string
	checksum [sha256.Size]byte
}

type appliedMigration struct {
	name     string
	checksum string
}

// Apply runs unapplied SQL migrations in numeric version order.
func Apply(ctx context.Context, pool *pgxpool.Pool, migrationsDir string) (applied []string, err error) {
	migrations, err := loadMigrations(migrationsDir)
	if err != nil {
		return nil, err
	}
	if len(migrations) == 0 {
		return nil, fmt.Errorf("no migrations found in %s", migrationsDir)
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire PostgreSQL connection: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1, $2)", advisoryLockNamespace, advisoryLockKey); err != nil {
		return nil, fmt.Errorf("acquire migration lock: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		var unlocked bool
		if unlockErr := conn.QueryRow(unlockCtx, "SELECT pg_advisory_unlock($1, $2)", advisoryLockNamespace, advisoryLockKey).Scan(&unlocked); unlockErr != nil {
			err = errors.Join(err, fmt.Errorf("release migration lock: %w", unlockErr))
		} else if !unlocked {
			err = errors.Join(err, errors.New("release migration lock: lock was not held"))
		}
	}()

	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version bigint PRIMARY KEY,
			name text NOT NULL,
			checksum text NOT NULL,
			applied_at timestamptz NOT NULL DEFAULT now()
		)`); err != nil {
		return nil, fmt.Errorf("create schema_migrations table: %w", err)
	}

	alreadyApplied, err := loadAppliedMigrations(ctx, conn)
	if err != nil {
		return nil, err
	}
	if err := validateHistory(migrations, alreadyApplied, migrationsDir); err != nil {
		return nil, err
	}
	for _, current := range migrations {
		if _, exists := alreadyApplied[current.version]; exists {
			continue
		}
		if err := applyOne(ctx, conn, current); err != nil {
			return applied, err
		}
		applied = append(applied, current.name)
	}
	return applied, nil
}

// Run connects to PostgreSQL, applies migrations, and reports what changed.
func Run(ctx context.Context, databaseURL, migrationsDir string, output io.Writer) error {
	if databaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if output == nil {
		return fmt.Errorf("migration output writer is required")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	applied, err := Apply(ctx, pool, migrationsDir)
	var outputErr error
	for _, name := range applied {
		if _, writeErr := fmt.Fprintf(output, "applied %s\n", name); writeErr != nil {
			outputErr = errors.Join(outputErr, fmt.Errorf("write migration status: %w", writeErr))
		}
	}
	if err != nil {
		return errors.Join(err, outputErr)
	}
	if outputErr != nil {
		return outputErr
	}
	if len(applied) == 0 {
		if _, err := fmt.Fprintln(output, "migrations already up to date"); err != nil {
			return fmt.Errorf("write migration status: %w", err)
		}
		return nil
	}
	if _, err := fmt.Fprintf(output, "migrations applied: %d\n", len(applied)); err != nil {
		return fmt.Errorf("write migration status: %w", err)
	}
	return nil
}

func validateHistory(migrations []migration, applied map[int64]appliedMigration, migrationsDir string) error {
	knownVersions := make(map[int64]migration, len(migrations))
	for _, current := range migrations {
		knownVersions[current.version] = current
	}

	versions := make([]int64, 0, len(applied))
	var highestApplied int64
	for version := range applied {
		versions = append(versions, version)
		if version > highestApplied {
			highestApplied = version
		}
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i] < versions[j] })
	for _, version := range versions {
		record := applied[version]
		current, exists := knownVersions[version]
		if !exists {
			return fmt.Errorf("applied migration %d (%s) is missing from %s", version, record.name, migrationsDir)
		}
		if record.name != current.name {
			return fmt.Errorf("migration %d was renamed from %s to %s; add a new migration instead", version, record.name, current.name)
		}
		if record.checksum != fmt.Sprintf("%x", current.checksum) {
			return fmt.Errorf("migration %s checksum changed; add a new migration instead", current.name)
		}
	}

	for _, current := range migrations {
		if _, exists := applied[current.version]; !exists && current.version <= highestApplied {
			return fmt.Errorf("unapplied migration %s is older than the highest applied version %d", current.name, highestApplied)
		}
	}
	return nil
}

func loadMigrations(dir string) ([]migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations directory %s: %w", dir, err)
	}

	migrations := make([]migration, 0, len(entries))
	versions := make(map[int64]string)
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".sql" {
			continue
		}
		matches := migrationFilename.FindStringSubmatch(entry.Name())
		if matches == nil {
			return nil, fmt.Errorf("invalid migration filename %q; expected NNNN_description.sql", entry.Name())
		}
		version, err := strconv.ParseInt(matches[1], 10, 64)
		if err != nil || version <= 0 {
			return nil, fmt.Errorf("invalid migration version in %q", entry.Name())
		}
		if previous, exists := versions[version]; exists {
			return nil, fmt.Errorf("duplicate migration version %d in %s and %s", version, previous, entry.Name())
		}

		content, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		if len(bytes.TrimSpace(content)) == 0 {
			return nil, fmt.Errorf("migration %s is empty", entry.Name())
		}
		if err := validateMigrationSQL(entry.Name(), string(content)); err != nil {
			return nil, err
		}

		versions[version] = entry.Name()
		migrations = append(migrations, migration{
			version:  version,
			name:     entry.Name(),
			sql:      string(content),
			checksum: sha256.Sum256(content),
		})
	}
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].version < migrations[j].version
	})
	for i, current := range migrations {
		expected := int64(i + 1)
		if current.version != expected {
			return nil, fmt.Errorf("migration versions must be contiguous starting at 0001: expected %04d, found %s", expected, current.name)
		}
	}
	return migrations, nil
}

func loadAppliedMigrations(ctx context.Context, conn *pgxpool.Conn) (map[int64]appliedMigration, error) {
	rows, err := conn.Query(ctx, "SELECT version, name, checksum FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, fmt.Errorf("read applied migrations: %w", err)
	}
	defer rows.Close()

	applied := make(map[int64]appliedMigration)
	for rows.Next() {
		var version int64
		var record appliedMigration
		if err := rows.Scan(&version, &record.name, &record.checksum); err != nil {
			return nil, fmt.Errorf("scan applied migration: %w", err)
		}
		applied[version] = record
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read applied migrations: %w", err)
	}
	return applied, nil
}

func applyOne(ctx context.Context, conn *pgxpool.Conn, current migration) (err error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", current.name, err)
	}
	committed := false
	defer func() {
		if committed {
			return
		}
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if rollbackErr := tx.Rollback(rollbackCtx); rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) {
			err = errors.Join(err, fmt.Errorf("rollback migration %s: %w", current.name, rollbackErr))
		}
	}()

	if _, err = tx.Exec(ctx, current.sql, pgx.QueryExecModeSimpleProtocol); err != nil {
		return fmt.Errorf("execute migration %s: %w", current.name, err)
	}
	if _, err = tx.Exec(ctx, `
		INSERT INTO schema_migrations (version, name, checksum)
		VALUES ($1, $2, $3)`, current.version, current.name, fmt.Sprintf("%x", current.checksum)); err != nil {
		return fmt.Errorf("record migration %s: %w", current.name, err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migration %s: %w", current.name, err)
	}
	committed = true
	return nil
}
