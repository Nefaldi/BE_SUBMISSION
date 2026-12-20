package middleware

import (
	"context"
	"net/http"
	"strings"

	jwtpkg "library-api/pkg/jwt"
	"library-api/pkg/response"
)

type contextKey string

const claimsContextKey contextKey = "auth_claims"

func Auth(jwtManager *jwtpkg.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Error(w, http.StatusUnauthorized, "header otorisasi tidak ditemukan")
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				response.Error(w, http.StatusUnauthorized, "format header otorisasi tidak valid")
				return
			}

			claims, err := jwtManager.ValidateToken(strings.TrimSpace(parts[1]))
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "token tidak valid atau sudah kedaluwarsa")
				return
			}

			ctx := context.WithValue(r.Context(), claimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		allowed[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := UserFromContext(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, "tidak terautentikasi")
				return
			}

			if _, permitted := allowed[claims.Role]; !permitted {
				response.Error(w, http.StatusForbidden, "akses ditolak: peran tidak memiliki izin")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func UserFromContext(ctx context.Context) (*jwtpkg.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*jwtpkg.Claims)
	return claims, ok
}
