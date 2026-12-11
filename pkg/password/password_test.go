package password_test

import (
	"testing"

	"library-api/pkg/password"
)

func TestHashAndVerify(t *testing.T) {
	hash, err := password.Hash("secret123")
	if err != nil {
		t.Fatalf("Hash returned error: %v", err)
	}
	if hash == "secret123" {
		t.Fatal("hash must not equal plaintext")
	}
	if !password.Verify(hash, "secret123") {
		t.Fatal("expected Verify to succeed for matching password")
	}
	if password.Verify(hash, "wrong-password") {
		t.Fatal("expected Verify to fail for non-matching password")
	}
}
