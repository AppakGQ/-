package handlers

import (
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/response"
	"github.com/AppakGQ/library-management-api/internal/services"
)

// ReaderHandler — обработчики /api/readers.
type ReaderHandler struct {
	svc *services.ReaderService
}

// NewReaderHandler создаёт обработчик читателей.
func NewReaderHandler(svc *services.ReaderService) *ReaderHandler { return &ReaderHandler{svc: svc} }

// GetAll — GET /api/readers?name=
func (h *ReaderHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	response.OK(w, http.StatusOK, h.svc.GetAll(r.URL.Query().Get("name")))
}

// Search — GET /api/readers/search?name= (поиск по имени или фамилии)
func (h *ReaderHandler) Search(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		response.Error(w, http.StatusBadRequest, "INVALID_QUERY", "Параметр name обязателен")
		return
	}
	response.OK(w, http.StatusOK, h.svc.GetAll(name))
}

// GetByID — GET /api/readers/{id}
func (h *ReaderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	reader, err := h.svc.GetByID(id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusOK, reader)
}

// Create — POST /api/readers
func (h *ReaderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in models.ReaderInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reader, err := h.svc.Create(in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusCreated, reader)
}

// Update — PUT /api/readers/{id}
func (h *ReaderHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in models.ReaderInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reader, err := h.svc.Update(id, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusOK, reader)
}

// Delete — DELETE /api/readers/{id}
func (h *ReaderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.svc.Delete(id); err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusOK, map[string]any{"deletedId": id})
}

// Loans — GET /api/readers/{id}/loans
func (h *ReaderHandler) Loans(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	loans, err := h.svc.Loans(id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusOK, loans)
}
