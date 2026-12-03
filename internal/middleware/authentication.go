package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/AppakGQ/library-management-api/internal/response"
	"github.com/AppakGQ/library-management-api/internal/services"
)

type ctxKey struct{}

// TokenParser — проверка JWT (реализуется services.TokenManager).
type TokenParser interface {
	Parse(token string) (*services.Claims, error)
}

// Authenticate проверяет заголовок "Authorization: Bearer <JWT>".
// Нет токена, неверная подпись или истёкший срок → 401.
func Authenticate(tokens TokenParser) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация: передайте JWT в заголовке Authorization")
				return
			}
			scheme, token, ok := strings.Cut(header, " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				response.Error(w, http.StatusUnauthorized, "INVALID_TOKEN", "Ожидается заголовок формата: Bearer <token>")
				return
			}
			claims, err := tokens.Parse(strings.TrimSpace(token))
			if errors.Is(err, services.ErrTokenExpired) {
				response.Error(w, http.StatusUnauthorized, "TOKEN_EXPIRED", "Срок действия токена истёк")
				return
			}
			if err != nil {
				response.Error(w, http.StatusUnauthorized, "INVALID_TOKEN", "Недействительный токен")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, claims)))
		})
	}
}

// ClaimsFrom достаёт данные токена из контекста запроса.
func ClaimsFrom(ctx context.Context) (*services.Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(*services.Claims)
	return c, ok
}
