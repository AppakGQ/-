package handlers

import (
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/services"
)

// BookHandler — обработчики /api/books. SQL здесь не выполняется: только вызовы сервиса.
type BookHandler struct {
	svc *services.BookService
}

// NewBookHandler создаёт обработчик книг.
func NewBookHandler(svc *services.BookService) *BookHandler { return &BookHandler{svc: svc} }

// GetAll — GET /api/books
func (h *BookHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	books, err := h.svc.GetAll(r.Context())
	reply(w, http.StatusOK, books, err)
}

// GetByID — GET /api/books/{id}
func (h *BookHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	book, err := h.svc.GetByID(r.Context(), id)
	reply(w, http.StatusOK, book, err)
}

// Create — POST /api/books
func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in models.BookInput
	if !decodeJSON(w, r, &in) {
		return
	}
	book, err := h.svc.Create(r.Context(), in)
	reply(w, http.StatusCreated, book, err)
}

// Update — PUT /api/books/{id}
func (h *BookHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in models.BookInput
	if !decodeJSON(w, r, &in) {
		return
	}
	book, err := h.svc.Update(r.Context(), id, in)
	reply(w, http.StatusOK, book, err)
}

// Delete — DELETE /api/books/{id}
func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := h.svc.Delete(r.Context(), id)
	reply(w, http.StatusOK, map[string]any{"deletedId": id}, err)
}

// Search — GET /api/books/search?title=&author=&genre=&year=
func (h *BookHandler) Search(w http.ResponseWriter, r *http.Request) {
	year, ok := queryInt(w, r, "year")
	if !ok {
		return
	}
	q := r.URL.Query()
	f := models.BookFilter{Title: q.Get("title"), Author: q.Get("author"), Genre: q.Get("genre"), Year: year}
	books, err := h.svc.Search(r.Context(), f)
	reply(w, http.StatusOK, books, err)
}
