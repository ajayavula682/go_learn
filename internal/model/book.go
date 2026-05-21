package model

import (
	"errors"
	"strings"
)

// Book represents a book in our bookstore inventory.
type Book struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Author   string  `json:"author"`
	ISBN     string  `json:"isbn"`
	Price    float64 `json:"price"`
	Quantity int     `json:"quantity"`
}

// Validate checks if the book has all required fields and valid data.
func (b *Book) Validate() error {
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("title is required and cannot be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("author is required and cannot be empty")
	}
	if strings.TrimSpace(b.ISBN) == "" {
		return errors.New("isbn is required and cannot be empty")
	}
	if b.Price <= 0 {
		return errors.New("price must be greater than zero")
	}
	if b.Quantity < 0 {
		return errors.New("quantity cannot be negative")
	}
	return nil
}
