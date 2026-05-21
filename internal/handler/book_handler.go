package handler

import (
	"encoding/json"
	"net/http"

	"go_learn/internal/model"
	"go_learn/internal/repository"
)

// BookHandler handles HTTP requests for books.
type BookHandler struct {
	repo repository.BookRepository
}

// NewBookHandler creates a new BookHandler instance.
func NewBookHandler(repo repository.BookRepository) *BookHandler {
	return &BookHandler{repo: repo}
}

// ListBooks handles GET /api/books.
func (h *BookHandler) ListBooks(w http.ResponseWriter, r *http.Request) {
	books := h.repo.GetAll()
	h.respondWithJSON(w, http.StatusOK, books)
}

// GetBook handles GET /api/books/{id}.
func (h *BookHandler) GetBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		h.respondWithError(w, http.StatusBadRequest, "Missing book ID")
		return
	}

	book, exists := h.repo.GetByID(id)
	if !exists {
		h.respondWithError(w, http.StatusNotFound, "Book not found")
		return
	}

	h.respondWithJSON(w, http.StatusOK, book)
}

// CreateBook handles POST /api/books.
func (h *BookHandler) CreateBook(w http.ResponseWriter, r *http.Request) {
	var book model.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if err := book.Validate(); err != nil {
		h.respondWithError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	createdBook := h.repo.Create(book)
	h.respondWithJSON(w, http.StatusCreated, createdBook)
}

// UpdateBook handles PUT /api/books/{id}.
func (h *BookHandler) UpdateBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		h.respondWithError(w, http.StatusBadRequest, "Missing book ID")
		return
	}

	var book model.Book
	if err := json.NewDecoder(r.Body).Decode(&book); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}
	defer r.Body.Close()

	if err := book.Validate(); err != nil {
		h.respondWithError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	updatedBook, exists := h.repo.Update(id, book)
	if !exists {
		h.respondWithError(w, http.StatusNotFound, "Book not found")
		return
	}

	h.respondWithJSON(w, http.StatusOK, updatedBook)
}

// DeleteBook handles DELETE /api/books/{id}.
func (h *BookHandler) DeleteBook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		h.respondWithError(w, http.StatusBadRequest, "Missing book ID")
		return
	}

	deleted := h.repo.Delete(id)
	if !deleted {
		h.respondWithError(w, http.StatusNotFound, "Book not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// respondWithError helper returns a structured error message.
func (h *BookHandler) respondWithError(w http.ResponseWriter, status int, message string) {
	h.respondWithJSON(w, status, map[string]string{"error": message})
}

// respondWithJSON helper writes a JSON response with status code.
func (h *BookHandler) respondWithJSON(w http.ResponseWriter, status int, data interface{}) {
	w.WriteHeader(status)
	if data != nil {
		if err := json.NewEncoder(w).Encode(data); err != nil {
			logError(err)
		}
	}
}

// logError helper for printing JSON serialization errors (avoiding standard logger imports).
func logError(err error) {
	// Simple print if error
	println("JSON Encode Error:", err.Error())
}
