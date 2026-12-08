package migrate

import (
	"fmt"
	"strings"
	"testing"
)

func TestValidateMigrationSQLRejectsTransactionControl(t *testing.T) {
	tests := []struct {
		name string
		sql  string
	}{
		{name: "commit", sql: "CREATE TABLE example (id int); COMMIT;"},
		{name: "rollback", sql: "ROLLBACK WORK;"},
		{name: "start transaction", sql: "START TRANSACTION;"},
		{name: "savepoint", sql: "SAVEPOINT checkpoint;"},
		{name: "release savepoint", sql: "RELEASE checkpoint;"},
		{name: "prepared transaction", sql: "PREPARE TRANSACTION 'tx';"},
		{name: "nested block comment", sql: "/* outer /* nested */ done */ BEGIN;"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMigrationSQL("0001_test.sql", tt.sql)
			if err == nil || !strings.Contains(err.Error(), "transaction-control statement") {
				t.Fatalf("validateMigrationSQL() error = %v, want transaction-control rejection", err)
			}
		})
	}
}

func TestValidateMigrationSQLAllowsTransactionWordsInLiteralsAndBodies(t *testing.T) {
	sqlText := `
		SELECT 'COMMIT;';
		SELECT E'escaped \' COMMIT';
		-- ROLLBACK;
		/* BEGIN; /* nested COMMIT; */ END; */
		DO $function$
		BEGIN
			PERFORM 'COMMIT';
		END
		$function$;
	`
	if err := validateMigrationSQL("0001_test.sql", sqlText); err != nil {
		t.Fatalf("validateMigrationSQL() error = %v", err)
	}
}

func TestValidateMigrationSQLRejectsUnterminatedLexicalRegions(t *testing.T) {
	for _, sqlText := range []string{"SELECT /* open", "DO $$ BEGIN;"} {
		if err := validateMigrationSQL("0001_test.sql", sqlText); err == nil {
			t.Errorf("validateMigrationSQL(%q) error = nil, want error", sqlText)
		}
	}
}

func TestValidateHistoryRejectsOutOfOrderAndChangedHistory(t *testing.T) {
	first := migration{version: 1, name: "0001_first.sql", checksum: [32]byte{1}}
	third := migration{version: 3, name: "0003_third.sql", checksum: [32]byte{3}}
	checksum := func(current migration) string {
		return fmt.Sprintf("%x", current.checksum)
	}

	tests := []struct {
		name       string
		migrations []migration
		applied    map[int64]appliedMigration
		wantErr    string
	}{
		{
			name:       "lower version introduced",
			migrations: []migration{first, {version: 2, name: "0002_late.sql", checksum: [32]byte{2}}, third},
			applied: map[int64]appliedMigration{
				1: {name: first.name, checksum: checksum(first)},
				3: {name: third.name, checksum: checksum(third)},
			},
			wantErr: "older than the highest applied version",
		},
		{
			name:       "checksum changed",
			migrations: []migration{first},
			applied:    map[int64]appliedMigration{1: {name: first.name, checksum: "changed"}},
			wantErr:    "checksum changed",
		},
		{
			name:       "historical migration missing",
			migrations: nil,
			applied:    map[int64]appliedMigration{1: {name: first.name, checksum: checksum(first)}},
			wantErr:    "is missing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateHistory(tt.migrations, tt.applied, "migrations")
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("validateHistory() error = %v, want substring %q", err, tt.wantErr)
			}
		})
	}
}
