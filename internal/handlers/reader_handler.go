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
	readers, err := h.svc.GetAll(r.Context(), r.URL.Query().Get("name"))
	reply(w, http.StatusOK, readers, err)
}

// Search — GET /api/readers/search?name= (поиск по имени или фамилии)
func (h *ReaderHandler) Search(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		response.Error(w, http.StatusBadRequest, "INVALID_QUERY", "Параметр name обязателен")
		return
	}
	readers, err := h.svc.GetAll(r.Context(), name)
	reply(w, http.StatusOK, readers, err)
}

// GetByID — GET /api/readers/{id}
func (h *ReaderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	reader, err := h.svc.GetByID(r.Context(), id)
	reply(w, http.StatusOK, reader, err)
}

// Create — POST /api/readers
func (h *ReaderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in models.ReaderInput
	if !decodeJSON(w, r, &in) {
		return
	}
	reader, err := h.svc.Create(r.Context(), in)
	reply(w, http.StatusCreated, reader, err)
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
	reader, err := h.svc.Update(r.Context(), id, in)
	reply(w, http.StatusOK, reader, err)
}

// Delete — DELETE /api/readers/{id}
func (h *ReaderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := h.svc.Delete(r.Context(), id)
	reply(w, http.StatusOK, map[string]any{"deletedId": id}, err)
}

// Loans — GET /api/readers/{id}/loans
func (h *ReaderHandler) Loans(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	loans, err := h.svc.Loans(r.Context(), id)
	reply(w, http.StatusOK, loans, err)
}
