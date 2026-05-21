package repository

import (
	"sync"

	"go_learn/internal/model"
)

// BookRepository defines the interface for Book data operations.
type BookRepository interface {
	GetAll() []model.Book
	GetByID(id string) (model.Book, bool)
	Create(book model.Book) model.Book
	Update(id string, book model.Book) (model.Book, bool)
	Delete(id string) bool
}

// InMemoryBookRepository implements BookRepository using a thread-safe in-memory map.
type InMemoryBookRepository struct {
	mu    sync.RWMutex
	books map[string]model.Book
}

// NewInMemoryBookRepository creates a new repository pre-populated with some sample books.
func NewInMemoryBookRepository() *InMemoryBookRepository {
	repo := &InMemoryBookRepository{
		books: make(map[string]model.Book),
	}

	// Pre-populate with sample data for a great out-of-the-box experience
	repo.Create(model.Book{
		Title:    "The Go Programming Language",
		Author:   "Alan A. A. Donovan & Brian W. Kernighan",
		ISBN:     "978-0134190440",
		Price:    39.99,
		Quantity: 10,
	})

	repo.Create(model.Book{
		Title:    "Designing Data-Intensive Applications",
		Author:   "Martin Kleppmann",
		ISBN:     "978-1449373320",
		Price:    44.99,
		Quantity: 5,
	})

	repo.Create(model.Book{
		Title:    "Clean Code",
		Author:   "Robert C. Martin",
		ISBN:     "978-0132350884",
		Price:    35.50,
		Quantity: 8,
	})

	return repo
}

// GetAll returns all books from the store.
func (r *InMemoryBookRepository) GetAll() []model.Book {
	r.mu.RLock()
	defer r.mu.RUnlock()

	books := make([]model.Book, 0, len(r.books))
	for _, book := range r.books {
		books = append(books, book)
	}
	return books
}

// GetByID retrieves a single book by its ID.
func (r *InMemoryBookRepository) GetByID(id string) (model.Book, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	book, exists := r.books[id]
	return book, exists
}

// Create inserts a new book into the store and assigns a simple sequential ID if needed.
func (r *InMemoryBookRepository) Create(book model.Book) model.Book {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate a simple ID based on length/timestamp or random simulation if none exists
	if book.ID == "" {
		// Use a UUID replacement/simple count to generate ID
		// In a real database, it would be UUID or auto-incrementing integer.
		// Since it is an in-memory DB, we will use a UUID-like prefix of the ISBN or a simple generator.
		book.ID = book.ISBN
		// If ISBN is already taken, let's just make it unique
		if _, exists := r.books[book.ID]; exists {
			book.ID = book.ISBN + "-1"
		}
	}

	r.books[book.ID] = book
	return book
}

// Update updates an existing book. Returns updated book and true if found.
func (r *InMemoryBookRepository) Update(id string, book model.Book) (model.Book, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.books[id]
	if !exists {
		return model.Book{}, false
	}

	book.ID = id // Keep ID consistent
	r.books[id] = book
	return book, true
}

// Delete removes a book from the store. Returns true if book existed and was deleted.
func (r *InMemoryBookRepository) Delete(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	_, exists := r.books[id]
	if !exists {
		return false
	}

	delete(r.books, id)
	return true
}
