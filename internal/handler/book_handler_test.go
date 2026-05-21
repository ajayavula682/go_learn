package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go_learn/internal/model"
	"go_learn/internal/repository"
)

func TestListBooks(t *testing.T) {
	repo := repository.NewInMemoryBookRepository()
	h := NewBookHandler(repo)

	req := httptest.NewRequest("GET", "/api/books", nil)
	rr := httptest.NewRecorder()

	h.ListBooks(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	var books []model.Book
	if err := json.NewDecoder(rr.Body).Decode(&books); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// We pre-populated 3 books
	if len(books) != 3 {
		t.Errorf("expected 3 pre-populated books, got %d", len(books))
	}
}

func TestGetBook(t *testing.T) {
	repo := repository.NewInMemoryBookRepository()
	h := NewBookHandler(repo)

	// Fetch existing book
	existingID := "978-0134190440" // Go Programming Language ISBN
	req := httptest.NewRequest("GET", "/api/books/"+existingID, nil)
	req.SetPathValue("id", existingID)
	rr := httptest.NewRecorder()

	h.GetBook(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	var book model.Book
	if err := json.NewDecoder(rr.Body).Decode(&book); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if book.ID != existingID {
		t.Errorf("expected book ID %s, got %s", existingID, book.ID)
	}

	// Fetch non-existing book
	req404 := httptest.NewRequest("GET", "/api/books/non-existent", nil)
	req404.SetPathValue("id", "non-existent")
	rr404 := httptest.NewRecorder()

	h.GetBook(rr404, req404)

	if rr404.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rr404.Code)
	}
}

func TestCreateBook(t *testing.T) {
	repo := repository.NewInMemoryBookRepository()
	h := NewBookHandler(repo)

	// Valid Payload
	newBook := model.Book{
		Title:    "The Pragmatic Programmer",
		Author:   "Andy Hunt & Dave Thomas",
		ISBN:     "978-0135957059",
		Price:    39.99,
		Quantity: 12,
	}

	body, _ := json.Marshal(newBook)
	req := httptest.NewRequest("POST", "/api/books", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	h.CreateBook(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rr.Code)
	}

	var created model.Book
	if err := json.NewDecoder(rr.Body).Decode(&created); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if created.Title != newBook.Title {
		t.Errorf("expected title %s, got %s", newBook.Title, created.Title)
	}

	// Invalid Payload (Missing title)
	invalidBook := model.Book{
		Author: "No Title Author",
		ISBN:   "12345",
		Price:  10.0,
	}
	invalidBody, _ := json.Marshal(invalidBook)
	reqInvalid := httptest.NewRequest("POST", "/api/books", bytes.NewBuffer(invalidBody))
	rrInvalid := httptest.NewRecorder()

	h.CreateBook(rrInvalid, reqInvalid)

	if rrInvalid.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, got %d", rrInvalid.Code)
	}
}
