package middleware

import (
	"net/http"
	"slices"

	"github.com/AppakGQ/library-management-api/internal/response"
)

// RequireRole пропускает запрос, только если роль из JWT входит в roles.
// Используется после Authenticate. Недостаточно прав → 403.
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFrom(r.Context())
			if !ok {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
				return
			}
			if !slices.Contains(roles, claims.Role) {
				response.Error(w, http.StatusForbidden, "FORBIDDEN", "Недостаточно прав доступа")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
