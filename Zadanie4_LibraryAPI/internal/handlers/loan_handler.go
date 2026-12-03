package handlers

import (
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/services"
)

// LoanHandler — обработчики /api/loans и /api/statistics.
type LoanHandler struct {
	svc *services.LoanService
}

// NewLoanHandler создаёт обработчик выдач.
func NewLoanHandler(svc *services.LoanService) *LoanHandler { return &LoanHandler{svc: svc} }

// GetAll — GET /api/loans
func (h *LoanHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	loans, err := h.svc.GetAll(r.Context())
	reply(w, http.StatusOK, loans, err)
}

// GetActive — GET /api/loans/active
func (h *LoanHandler) GetActive(w http.ResponseWriter, r *http.Request) {
	loans, err := h.svc.GetActive(r.Context())
	reply(w, http.StatusOK, loans, err)
}

// GetByID — GET /api/loans/{id}
func (h *LoanHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	loan, err := h.svc.GetByID(r.Context(), id)
	reply(w, http.StatusOK, loan, err)
}

// Create — POST /api/loans (транзакция в сервисе)
func (h *LoanHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in models.LoanInput
	if !decodeJSON(w, r, &in) {
		return
	}
	loan, err := h.svc.Create(r.Context(), in)
	reply(w, http.StatusCreated, loan, err)
}

// Return — PUT /api/loans/{id}/return (транзакция в сервисе)
func (h *LoanHandler) Return(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	loan, err := h.svc.Return(r.Context(), id)
	reply(w, http.StatusOK, loan, err)
}

// Statistics — GET /api/statistics
func (h *LoanHandler) Statistics(w http.ResponseWriter, r *http.Request) {
	st, err := h.svc.Statistics(r.Context())
	reply(w, http.StatusOK, st, err)
}
