package acl

import "testing"

func TestBuildOrderingKey(t *testing.T) {
	key, err := BuildOrderingKey("tenant-1", "11111111-1111-1111-1111-111111111111", "invoice-100")
	if err != nil {
		t.Fatal(err)
	}
	want := "tenant-1:11111111-1111-1111-1111-111111111111:sales:invoice-100"
	if key != want {
		t.Fatalf("ordering key = %q, want %q", key, want)
	}
}

func TestBuildOrderingKeyRejectsInvalidCompany(t *testing.T) {
	if _, err := BuildOrderingKey("tenant-1", "invalid", "invoice-100"); err == nil {
		t.Fatal("expected invalid company_id error")
	}
}
