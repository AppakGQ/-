package handlers

import (
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/response"
	"github.com/AppakGQ/library-management-api/internal/services"
)

// BookHandler — обработчики /api/books.
type BookHandler struct {
	svc *services.BookService
}

// NewBookHandler создаёт обработчик книг.
func NewBookHandler(svc *services.BookService) *BookHandler { return &BookHandler{svc: svc} }

// GetAll — GET /api/books
func (h *BookHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	response.OK(w, http.StatusOK, h.svc.GetAll())
}

// GetByID — GET /api/books/{id}
func (h *BookHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	book, err := h.svc.GetByID(id)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusOK, book)
}

// Create — POST /api/books
func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var in models.BookInput
	if !decodeJSON(w, r, &in) {
		return
	}
	book, err := h.svc.Create(in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusCreated, book)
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
	book, err := h.svc.Update(id, in)
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, http.StatusOK, book)
}

// Delete — DELETE /api/books/{id}
func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request) {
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

// Search — GET /api/books/search?title=&author=&genre=&year=
func (h *BookHandler) Search(w http.ResponseWriter, r *http.Request) {
	year, ok := queryInt(w, r, "year")
	if !ok {
		return
	}
	q := r.URL.Query()
	f := models.BookFilter{Title: q.Get("title"), Author: q.Get("author"), Genre: q.Get("genre"), Year: year}
	response.OK(w, http.StatusOK, h.svc.Search(f))
}
