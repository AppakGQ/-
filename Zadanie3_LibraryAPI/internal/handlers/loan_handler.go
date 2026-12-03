package handlers

import (
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/response"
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
	response.OK(w, http.StatusOK, h.svc.GetAll())
}

// GetActive — GET /api/loans/active
func (h *LoanHandler) GetActive(w http.ResponseWriter, r *http.Request) {
	response.OK(w, http.StatusOK, h.svc.GetActive())
}

// GetByID — GET /api/loans/{id}
func (h *LoanHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	loan, err := h.svc.GetByID(id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusOK, loan)
}

// Create — POST /api/loans
func (h *LoanHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in models.LoanInput
	if !decodeJSON(w, r, &in) {
		return
	}
	loan, err := h.svc.Create(in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusCreated, loan)
}

// Return — PUT /api/loans/{id}/return
func (h *LoanHandler) Return(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	loan, err := h.svc.Return(id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusOK, loan)
}

// Statistics — GET /api/statistics
func (h *LoanHandler) Statistics(w http.ResponseWriter, r *http.Request) {
	response.OK(w, http.StatusOK, h.svc.Statistics())
}
