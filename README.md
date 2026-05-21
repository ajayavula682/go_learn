# Bookstore REST API in Go

A clean, modern, and high-performance sample REST API written in Go. This project showcases standard REST design patterns, modern routing features (introduced in Go 1.22+), structured JSON request/response formats, thread-safe in-memory database operations, custom HTTP middlewares, and automated unit tests—all built using **zero external dependencies** (strictly Go's robust standard library).

---

## Features
- **Modern Routing**: Utilizes standard library `net/http` router with pattern matching (`GET /api/books/{id}`).
- **Zero External Dependencies**: Fast, lightweight, and robust.
- **Thread-Safe In-Memory DB**: Synchronized via `sync.RWMutex`.
- **Custom Middleware**:
  - **Request Logger**: Captures and logs request methods, paths, status codes, and execution durations.
  - **Panic Recovery**: Recovers from unexpected handler runtime panics and returns structured `500 Internal Server Error` responses.
  - **JSON Header Injector**: Injects `Content-Type: application/json` standard headers automatically.
- **Input Validation**: Ensures valid titles, authors, and positive pricing.
- **Structured JSON Errors**: Clean error shapes for easy client-side processing.

---

## Project Structure
```text
go_learn/
├── cmd/
│   └── api/
│       └── main.go                  # Main entry point: wires dependencies and starts the server
├── internal/
│   ├── model/
│   │   └── book.go                  # Book domain model and validation
│   ├── repository/
│   │   └── book_repo.go             # Thread-safe in-memory book database
│   ├── handler/
│   │   ├── book_handler.go          # REST API route handlers
│   │   └── book_handler_test.go     # Automated unit tests for handlers
│   └── middleware/
│       └── middleware.go            # Request logging, Recovery, and JSON headers middleware
├── go.mod                           # Go module definition
└── README.md                        # Documentation and curl examples
```

---

## Getting Started

### 1. Run the Server
From the root of the workspace directory, run:
```bash
go run cmd/api/main.go
```
The server will start up on **`http://localhost:8080`**. Three sample books are automatically pre-loaded into memory for immediate testing!

### 2. Run Automated Unit Tests
To run all tests and verify handler correctness, run:
```bash
go test -v ./internal/...
```

---

## REST Endpoints & Sample Requests

You can use `curl` or any API client (like Postman or Bruno) to interact with the API.

### 1. List All Books (`GET /api/books`)
Retrieve all books currently in the bookstore inventory.
```bash
curl -i http://localhost:8080/api/books
```

### 2. Get a Specific Book (`GET /api/books/{id}`)
Get details of a book using its ID (its ISBN by default).
```bash
curl -i http://localhost:8080/api/books/978-0134190440
```

### 3. Create a Book (`POST /api/books`)
Add a new book to the inventory.
```bash
curl -i -X POST http://localhost:8080/api/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "The Pragmatic Programmer",
    "author": "Andy Hunt & Dave Thomas",
    "isbn": "978-0135957059",
    "price": 39.99,
    "quantity": 12
  }'
```

### 4. Update a Book (`PUT /api/books/{id}`)
Update details of an existing book.
```bash
curl -i -X PUT http://localhost:8080/api/books/978-0135957059 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "The Pragmatic Programmer: 20th Anniversary Edition",
    "author": "Andy Hunt & Dave Thomas",
    "isbn": "978-0135957059",
    "price": 42.50,
    "quantity": 15
  }'
```

### 5. Delete a Book (`DELETE /api/books/{id}`)
Remove a book from the bookstore inventory.
```bash
curl -i -X DELETE http://localhost:8080/api/books/978-0135957059
```
