package jwt_test

import (
	"testing"
	"time"

	jwtpkg "library-api/pkg/jwt"
)

func TestGenerateAndValidateToken(t *testing.T) {
	mgr := jwtpkg.NewManager("super-secret-test-key", time.Hour)

	token, err := mgr.GenerateToken(42, "alice@example.com", "anggota")
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	claims, err := mgr.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken returned error: %v", err)
	}

	if claims.UserID != 42 || claims.Email != "alice@example.com" || claims.Role != "anggota" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestValidateTokenRejectsWrongSecret(t *testing.T) {
	issuer := jwtpkg.NewManager("secret-a", time.Hour)
	verifier := jwtpkg.NewManager("secret-b", time.Hour)

	token, err := issuer.GenerateToken(1, "user@example.com", "admin")
	if err != nil {
		t.Fatalf("GenerateToken returned error: %v", err)
	}

	if _, err := verifier.ValidateToken(token); err == nil {
		t.Fatal("expected error when validating with wrong secret, got nil")
	}
}
