package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"library-api/internal/middleware"
	"library-api/internal/model"
	jwtpkg "library-api/pkg/jwt"
)

func TestAuthMiddleware(t *testing.T) {
	jwtMgr := jwtpkg.NewManager("middleware-test-secret", time.Hour)
	authMW := middleware.Auth(jwtMgr)

	okHandler := authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := middleware.UserFromContext(r.Context())
		if !ok || claims.UserID != 7 || claims.Role != model.RoleMember {
			t.Fatalf("unexpected claims in context: ok=%v claims=%+v", ok, claims)
		}
		w.WriteHeader(http.StatusOK)
	}))

	// 1. Missing Authorization header -> 401
	rec := httptest.NewRecorder()
	okHandler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing header, got %d", rec.Code)
	}

	// 2. Wrong header format -> 401
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Basic abcdef")
	rec = httptest.NewRecorder()
	okHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid format, got %d", rec.Code)
	}

	// 3. Invalid token -> 401
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer not-a-valid-jwt")
	rec = httptest.NewRecorder()
	okHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", rec.Code)
	}

	// 4. Valid token -> 200
	token, err := jwtMgr.GenerateToken(7, "anggota@example.com", model.RoleMember)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	okHandler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid token, got %d", rec.Code)
	}
}

func TestRequireRoleMiddleware(t *testing.T) {
	jwtMgr := jwtpkg.NewManager("role-test-secret", time.Hour)
	authMW := middleware.Auth(jwtMgr)
	adminOnly := middleware.RequireRole(model.RoleAdmin)

	target := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// 1. Without auth context -> 401
	rec := httptest.NewRecorder()
	adminOnly(target).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without context, got %d", rec.Code)
	}

	// 2. Member accessing admin-only route -> 403
	memberToken, err := jwtMgr.GenerateToken(2, "member@example.com", model.RoleMember)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+memberToken)
	rec = httptest.NewRecorder()
	authMW(adminOnly(target)).ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member role, got %d", rec.Code)
	}

	// 3. Admin accessing admin-only route -> 200
	adminToken, err := jwtMgr.GenerateToken(1, "admin@example.com", model.RoleAdmin)
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	req = httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	rec = httptest.NewRecorder()
	authMW(adminOnly(target)).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin role, got %d", rec.Code)
	}
}
