package router

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/AppakGQ/library-management-api/internal/handlers"
	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/services"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Эти тесты не требуют PostgreSQL: запросы отклоняются middleware до обращения к БД.

const secret = "test-secret-test-secret-test-secret-123"

type envelope struct {
	StatusCode int             `json:"statusCode"`
	IsSuccess  bool            `json:"isSuccess"`
	Result     json.RawMessage `json:"result"`
	ErrorCode  *string         `json:"errorCode"`
}

func newServer(db *sql.DB) (http.Handler, *services.TokenManager) {
	tm := services.NewTokenManager(secret, time.Hour)
	h := New(Handlers{
		Health:  handlers.NewHealthHandler(db),
		Auth:    handlers.NewAuthHandler(services.NewAuthService(nil, tm)),
		Books:   handlers.NewBookHandler(services.NewBookService(nil, nil, nil)),
		Readers: handlers.NewReaderHandler(services.NewReaderService(nil, nil, nil)),
		Loans:   handlers.NewLoanHandler(services.NewLoanService(nil, nil, nil, nil)),
	}, Config{Tokens: tm})
	return h, tm
}

func do(t *testing.T, h http.Handler, method, path, token, body string) (int, envelope) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("ответ не JSON: %s", rec.Body.String())
	}
	if env.StatusCode != rec.Code {
		t.Fatalf("statusCode в теле (%d) != HTTP (%d)", env.StatusCode, rec.Code)
	}
	return rec.Code, env
}

func code(env envelope) string {
	if env.ErrorCode == nil {
		return ""
	}
	return *env.ErrorCode
}

func TestHealthIsPublic(t *testing.T) {
	h, _ := newServer(nil)
	if c, env := do(t, h, "GET", "/api/health", "", ""); c != http.StatusOK || !env.IsSuccess {
		t.Fatalf("ожидался 200, получено %d", c)
	}
}

func TestHealthDBUnavailableReturns503(t *testing.T) {
	db, _ := sql.Open("pgx", "postgres://nobody:secret@127.0.0.1:1/none?connect_timeout=1")
	defer db.Close()
	h, _ := newServer(db)
	c, env := do(t, h, "GET", "/api/health/db", "", "")
	if c != http.StatusServiceUnavailable || code(env) != "DB_UNAVAILABLE" {
		t.Fatalf("ожидался 503 DB_UNAVAILABLE, получено %d", c)
	}
	if strings.Contains(string(env.Result), "nobody") || strings.Contains(string(env.Result), "secret") {
		t.Fatal("ответ раскрывает реквизиты БД")
	}
}

func TestProtectedWithoutTokenReturns401(t *testing.T) {
	h, _ := newServer(nil)
	for _, p := range []string{"/api/books", "/api/readers", "/api/statistics", "/api/auth/me"} {
		if c, env := do(t, h, "GET", p, "", ""); c != http.StatusUnauthorized || code(env) != "UNAUTHORIZED" {
			t.Fatalf("%s: ожидался 401, получено %d", p, c)
		}
	}
}

func TestInvalidAndExpiredTokenReturn401(t *testing.T) {
	h, tm := newServer(nil)
	if c, env := do(t, h, "GET", "/api/books", "abc.def.ghi", ""); c != http.StatusUnauthorized || code(env) != "INVALID_TOKEN" {
		t.Fatalf("некорректный токен: %d %s", c, code(env))
	}
	foreign, _, _ := services.NewTokenManager("another-secret-another-secret-12345", time.Hour).GenerateWithTTL(1, "ADMIN", time.Hour)
	if c, _ := do(t, h, "GET", "/api/books", foreign, ""); c != http.StatusUnauthorized {
		t.Fatalf("чужая подпись: ожидался 401, получено %d", c)
	}
	expired, _, _ := tm.GenerateWithTTL(1, models.RoleAdmin, -time.Minute)
	if c, env := do(t, h, "GET", "/api/books", expired, ""); c != http.StatusUnauthorized || code(env) != "TOKEN_EXPIRED" {
		t.Fatalf("просроченный токен: %d %s", c, code(env))
	}
}

func TestUserRoleGetsForbidden403(t *testing.T) {
	h, tm := newServer(nil)
	userToken, _, _ := tm.GenerateWithTTL(7, models.RoleUser, time.Hour)
	cases := []struct{ method, path string }{
		{"POST", "/api/books"}, {"PUT", "/api/books/1"}, {"DELETE", "/api/books/1"},
		{"GET", "/api/readers"}, {"POST", "/api/loans"}, {"GET", "/api/statistics"},
		{"GET", "/api/readers/1/loans"},
	}
	for _, tc := range cases {
		if c, env := do(t, h, tc.method, tc.path, userToken, `{}`); c != http.StatusForbidden || code(env) != "FORBIDDEN" {
			t.Fatalf("%s %s: ожидался 403, получено %d", tc.method, tc.path, c)
		}
	}
}

func TestUnknownRouteAndMethod(t *testing.T) {
	h, _ := newServer(nil)
	if c, _ := do(t, h, "GET", "/api/unknown", "", ""); c != http.StatusNotFound {
		t.Fatalf("ожидался 404, получено %d", c)
	}
	if c, _ := do(t, h, "PATCH", "/api/books/1", "", ""); c != http.StatusMethodNotAllowed {
		t.Fatalf("ожидался 405, получено %d", c)
	}
	if c, _ := do(t, h, "GET", "/api/auth/login", "", ""); c != http.StatusMethodNotAllowed {
		t.Fatalf("ожидался 405, получено %d", c)
	}
	if c, _ := do(t, h, "POST", "/api/auth/login", "", `{"email":`); c != http.StatusBadRequest {
		t.Fatalf("битый JSON: ожидался 400, получено %d", c)
	}
}
