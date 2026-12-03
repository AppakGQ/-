package handlers

import (
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/middleware"
	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/response"
	"github.com/AppakGQ/library-management-api/internal/services"
)

// AuthHandler — обработчики /api/auth.
type AuthHandler struct {
	svc *services.AuthService
}

// NewAuthHandler создаёт обработчик аутентификации.
func NewAuthHandler(svc *services.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

// Register — POST /api/auth/register (публичный, роль USER)
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var in models.RegisterInput
	if !decodeJSON(w, r, &in) {
		return
	}
	user, err := h.svc.Register(r.Context(), in)
	reply(w, http.StatusCreated, user, err)
}

// Login — POST /api/auth/login (публичный, возвращает JWT)
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var in models.LoginInput
	if !decodeJSON(w, r, &in) {
		return
	}
	res, err := h.svc.Login(r.Context(), in)
	reply(w, http.StatusOK, res, err)
}

// Me — GET /api/auth/me (любой аутентифицированный пользователь)
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFrom(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}
	user, err := h.svc.Me(r.Context(), claims.UserID)
	reply(w, http.StatusOK, user, err)
}
