// Package router — регистрация маршрутов (http.ServeMux, Go 1.22+ шаблоны).
package router

import (
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/handlers"
	"github.com/AppakGQ/library-management-api/internal/middleware"
	"github.com/AppakGQ/library-management-api/internal/response"
)

// New регистрирует все 19 endpoints (18 из таблицы задания + поиск читателей по имени) и оборачивает mux в middleware.
func New(books *handlers.BookHandler, readers *handlers.ReaderHandler, loans *handlers.LoanHandler) http.Handler {
	mux := http.NewServeMux()

	// ---------- Books (6) ----------
	mux.HandleFunc("GET /api/books", books.GetAll)
	mux.HandleFunc("POST /api/books", books.Create)
	mux.HandleFunc("GET /api/books/search", books.Search)
	mux.HandleFunc("GET /api/books/{id}", books.GetByID)
	mux.HandleFunc("PUT /api/books/{id}", books.Update)
	mux.HandleFunc("DELETE /api/books/{id}", books.Delete)

	// ---------- Readers (7) ----------
	mux.HandleFunc("GET /api/readers", readers.GetAll)
	mux.HandleFunc("GET /api/readers/search", readers.Search)
	mux.HandleFunc("POST /api/readers", readers.Create)
	mux.HandleFunc("GET /api/readers/{id}", readers.GetByID)
	mux.HandleFunc("PUT /api/readers/{id}", readers.Update)
	mux.HandleFunc("DELETE /api/readers/{id}", readers.Delete)
	mux.HandleFunc("GET /api/readers/{id}/loans", readers.Loans)

	// ---------- Loans (5) + Statistics (1) ----------
	mux.HandleFunc("GET /api/loans", loans.GetAll)
	mux.HandleFunc("POST /api/loans", loans.Create)
	mux.HandleFunc("GET /api/loans/active", loans.GetActive)
	mux.HandleFunc("GET /api/loans/{id}", loans.GetByID)
	mux.HandleFunc("PUT /api/loans/{id}/return", loans.Return)
	mux.HandleFunc("GET /api/statistics", loans.Statistics)

	// ---------- 405: известный путь, но неподдерживаемый метод ----------
	// Шаблон без метода менее специфичен, поэтому срабатывает только тогда,
	// когда ни один шаблон с методом не подошёл.
	for _, p := range []string{
		"/api/books", "/api/books/{id}",
		"/api/readers", "/api/readers/{id}", "/api/readers/{id}/loans",
		"/api/loans", "/api/loans/{id}", "/api/loans/{id}/return",
		"/api/statistics",
	} {
		mux.HandleFunc(p, methodNotAllowed)
	}

	// ---------- 404: неизвестный маршрут ----------
	mux.HandleFunc("/", notFound)

	return middleware.Recovery(middleware.Logging(mux))
}

func methodNotAllowed(w http.ResponseWriter, r *http.Request) {
	response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Метод "+r.Method+" не поддерживается для "+r.URL.Path)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	response.Error(w, http.StatusNotFound, "ROUTE_NOT_FOUND", "Маршрут "+r.URL.Path+" не найден")
}
