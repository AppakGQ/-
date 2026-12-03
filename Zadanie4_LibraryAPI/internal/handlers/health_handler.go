package handlers

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/AppakGQ/library-management-api/internal/database"
	"github.com/AppakGQ/library-management-api/internal/response"
)

// HealthHandler — проверки работоспособности.
type HealthHandler struct {
	db      *sql.DB
	started time.Time
}

// NewHealthHandler создаёт обработчик health-check.
func NewHealthHandler(db *sql.DB) *HealthHandler { return &HealthHandler{db: db, started: time.Now()} }

// Health — GET /api/health
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.OK(w, http.StatusOK, map[string]any{
		"status":        "UP",
		"uptimeSeconds": int(time.Since(h.started).Seconds()),
	})
}

// DB — GET /api/health/db. Возвращает только состояние, без реквизитов подключения.
func (h *HealthHandler) DB(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	if err := database.Ping(r.Context(), h.db); err != nil {
		response.Error(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "База данных временно недоступна")
		return
	}
	response.OK(w, http.StatusOK, map[string]any{
		"database":  "UP",
		"latencyMs": time.Since(start).Milliseconds(),
	})
}
