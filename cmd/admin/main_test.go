package main

import (
	"testing"

	"github.com/google/uuid"
)

func TestParseBootstrapAdminArgs(t *testing.T) {
	tenantID := uuid.New()
	companyID := uuid.New()
	userID := uuid.New()

	gotTenant, gotCompany, gotUser, gotUsername, gotPassword, err := parseBootstrapAdminArgs([]string{
		"--tenant", tenantID.String(),
		"--company", companyID.String(),
		"--user", userID.String(),
		"--username", "admin",
		"--password", "admin123",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotTenant != tenantID || gotCompany != companyID || gotUser != userID {
		t.Fatalf("parsed UUIDs mismatch: got (%s, %s, %s)", gotTenant, gotCompany, gotUser)
	}
	if gotUsername != "admin" || gotPassword != "admin123" {
		t.Fatalf("parsed credentials mismatch: got (%s, %s)", gotUsername, gotPassword)
	}

	if _, _, _, _, _, err := parseBootstrapAdminArgs([]string{"--tenant", "invalid"}); err == nil {
		t.Fatal("expected error for invalid/missing UUIDs")
	}
	if _, _, _, _, _, err := parseBootstrapAdminArgs([]string{
		"--tenant", uuid.Nil.String(),
		"--company", companyID.String(),
		"--user", userID.String(),
		"--password", "x",
	}); err == nil {
		t.Fatal("expected error for nil tenant UUID")
	}
	if _, _, _, _, _, err := parseBootstrapAdminArgs([]string{
		"--tenant", tenantID.String(),
		"--company", companyID.String(),
		"--user", userID.String(),
		"--username", "admin",
	}); err == nil {
		t.Fatal("expected error for missing password")
	}
}
