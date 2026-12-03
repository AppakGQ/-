// Package router — регистрация маршрутов (http.ServeMux, шаблоны Go 1.22+).
// Маршруты разделены на публичные и защищённые (JWT + роль).
package router

import (
	"net/http"
	"time"

	"github.com/AppakGQ/library-management-api/internal/handlers"
	"github.com/AppakGQ/library-management-api/internal/middleware"
	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/response"
)

// Handlers — набор обработчиков, который регистрирует роутер.
type Handlers struct {
	Health  *handlers.HealthHandler
	Auth    *handlers.AuthHandler
	Books   *handlers.BookHandler
	Readers *handlers.ReaderHandler
	Loans   *handlers.LoanHandler
}

// Config — параметры роутера.
type Config struct {
	Tokens         middleware.TokenParser
	RequestTimeout time.Duration
}

// New регистрирует 24 endpoints: 19 из Задания 3 + 5 новых (health ×2, auth ×3).
func New(h Handlers, cfg Config) http.Handler {
	mux := http.NewServeMux()

	// Цепочки middleware: Authenticate (401) → RequireRole (403) → handler.
	auth := middleware.Authenticate(cfg.Tokens)
	anyRole := func(fn http.HandlerFunc) http.Handler {
		return auth(middleware.RequireRole(models.RoleUser, models.RoleAdmin)(fn))
	}
	admin := func(fn http.HandlerFunc) http.Handler {
		return auth(middleware.RequireRole(models.RoleAdmin)(fn))
	}

	// ---------- Публичные (JWT не нужен) ----------
	mux.HandleFunc("GET /api/health", h.Health.Health)
	mux.HandleFunc("GET /api/health/db", h.Health.DB)
	mux.HandleFunc("POST /api/auth/register", h.Auth.Register)
	mux.HandleFunc("POST /api/auth/login", h.Auth.Login)

	// ---------- Любой аутентифицированный пользователь (USER, ADMIN) ----------
	mux.Handle("GET /api/auth/me", anyRole(h.Auth.Me))
	mux.Handle("GET /api/books", anyRole(h.Books.GetAll))
	mux.Handle("GET /api/books/search", anyRole(h.Books.Search))
	mux.Handle("GET /api/books/{id}", anyRole(h.Books.GetByID))

	// ---------- Только ADMIN ----------
	mux.Handle("POST /api/books", admin(h.Books.Create))
	mux.Handle("PUT /api/books/{id}", admin(h.Books.Update))
	mux.Handle("DELETE /api/books/{id}", admin(h.Books.Delete))

	mux.Handle("GET /api/readers", admin(h.Readers.GetAll))
	mux.Handle("GET /api/readers/search", admin(h.Readers.Search))
	mux.Handle("POST /api/readers", admin(h.Readers.Create))
	mux.Handle("GET /api/readers/{id}", admin(h.Readers.GetByID))
	mux.Handle("PUT /api/readers/{id}", admin(h.Readers.Update))
	mux.Handle("DELETE /api/readers/{id}", admin(h.Readers.Delete))
	mux.Handle("GET /api/readers/{id}/loans", admin(h.Readers.Loans))

	mux.Handle("GET /api/loans", admin(h.Loans.GetAll))
	mux.Handle("POST /api/loans", admin(h.Loans.Create))
	mux.Handle("GET /api/loans/active", admin(h.Loans.GetActive))
	mux.Handle("GET /api/loans/{id}", admin(h.Loans.GetByID))
	mux.Handle("PUT /api/loans/{id}/return", admin(h.Loans.Return))
	mux.Handle("GET /api/statistics", admin(h.Loans.Statistics))

	// ---------- 405: известный путь, неподдерживаемый метод ----------
	// Шаблон без метода менее специфичен и срабатывает, только если
	// ни один шаблон с методом не подошёл.
	for _, p := range []string{
		"/api/health", "/api/health/db", "/api/auth/register", "/api/auth/login", "/api/auth/me",
		"/api/books", "/api/books/{id}",
		"/api/readers", "/api/readers/{id}", "/api/readers/{id}/loans",
		"/api/loans", "/api/loans/{id}", "/api/loans/{id}/return",
		"/api/statistics",
	} {
		mux.HandleFunc(p, methodNotAllowed)
	}

	// ---------- 404: неизвестный маршрут ----------
	mux.HandleFunc("/", notFound)

	timeout := cfg.RequestTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return middleware.Recovery(middleware.Logging(middleware.Timeout(timeout)(mux)))
}

func methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Метод "+r.Method+" не поддерживается для "+r.URL.Path)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	response.Error(w, http.StatusNotFound, "ROUTE_NOT_FOUND", "Маршрут "+r.URL.Path+" не найден")
}
