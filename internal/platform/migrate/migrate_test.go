package migrate

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadMigrationsSortsByNumericVersion(t *testing.T) {
	dir := t.TempDir()
	writeMigration(t, dir, "00002_second.sql", "SELECT 2;")
	writeMigration(t, dir, "0001_first.sql", "SELECT 1;")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}

	migrations, err := loadMigrations(dir)
	if err != nil {
		t.Fatalf("loadMigrations() error = %v", err)
	}
	got := []int64{migrations[0].version, migrations[1].version}
	if want := []int64{1, 2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("migration versions = %v, want %v", got, want)
	}
}

func TestLoadProjectMigrations(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "migrations")
	migrations, err := loadMigrations(dir)
	if err != nil {
		t.Fatalf("load project migrations: %v", err)
	}
	if len(migrations) == 0 {
		t.Fatal("project migrations are empty")
	}
}

func TestLoadMigrationsRejectsInvalidFiles(t *testing.T) {
	tests := []struct {
		name        string
		files       map[string]string
		wantErrPart string
	}{
		{
			name:        "malformed filename",
			files:       map[string]string{"initial.sql": "SELECT 1;"},
			wantErrPart: "invalid migration filename",
		},
		{
			name: "duplicate version",
			files: map[string]string{
				"0001_first.sql":  "SELECT 1;",
				"0001_second.sql": "SELECT 2;",
			},
			wantErrPart: "duplicate migration version",
		},
		{
			name:        "empty migration",
			files:       map[string]string{"0001_empty.sql": " \n\t"},
			wantErrPart: "is empty",
		},
		{
			name:        "zero version",
			files:       map[string]string{"0000_zero.sql": "SELECT 1;"},
			wantErrPart: "invalid migration version",
		},
		{
			name: "version gap",
			files: map[string]string{
				"0001_first.sql": "SELECT 1;",
				"0003_third.sql": "SELECT 3;",
			},
			wantErrPart: "must be contiguous",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, content := range tt.files {
				writeMigration(t, dir, name, content)
			}
			_, err := loadMigrations(dir)
			if err == nil || !strings.Contains(err.Error(), tt.wantErrPart) {
				t.Fatalf("loadMigrations() error = %v, want substring %q", err, tt.wantErrPart)
			}
		})
	}
}

func writeMigration(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
