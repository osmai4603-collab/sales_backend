package password_test

import (
	"testing"

	"github.com/osmai4603-collab/sales_backend/internal/modules/security/internal/password"
)

func TestHashAndVerify(t *testing.T) {
	hash1, err := password.Hash("admin123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	hash2, err := password.Hash("admin123")
	if err != nil {
		t.Fatalf("hash password second time: %v", err)
	}
	if hash1 == hash2 {
		t.Fatal("expected unique salts per hash")
	}
	if !password.Verify("admin123", hash1) {
		t.Fatal("expected matching password to verify")
	}
	if password.Verify("wrong", hash1) {
		t.Fatal("expected wrong password to fail verification")
	}
	if password.Verify("admin123", "malformed") {
		t.Fatal("expected malformed hash to fail verification")
	}
	if _, err := password.Hash("   "); err == nil {
		t.Fatal("expected empty password to return error")
	}
}
