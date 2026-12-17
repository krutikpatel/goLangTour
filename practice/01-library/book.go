package main

import (
	"errors"
	"fmt"
)

// ErrNoCopies is returned when a book has no copies left to check out.
var ErrNoCopies = errors.New("no copies left")

// Author describes who wrote a book.
type Author struct {
	Name    string
	Country string
}

// Book is a title on the library's shelf.
//
// Author is embedded, so its fields are promoted: for a Book b you can
// write b.Name instead of b.Author.Name.
type Book struct {
	Author			// embedded: field name is Author, type is Author. Advantage is , just access its fields using b.Name rather than b.Author.Name
	Title  string
	Year   int
	Copies int
}

// NewBook builds a Book and checks its fields.
//
// TODO (task 1):
//   - Return an error if title is empty.
//   - Return an error if copies is negative.
//   - Otherwise return the Book (use a struct literal) and a nil error.
func NewBook(title string, author Author, year, copies int) (Book, error) {
	if title == "" {
		return Book{}, errors.New("Title is nil") // we cant put nil for Book, because its struct
	}
	if copies < 0 {
		return Book{}, errors.New("Copies is negative")
	}
	return Book{Author: author, Title: title, Year: year, Copies: copies}, nil
}

// String formats a book as `Title (Year) by Name`, for example
// `The Go Programming Language (2015) by Alan Donovan`.
//
// It has a value receiver: it only reads the book.
//
// TODO (task 2)
func (b Book) String() string {
	//return b.Title + " (" + b.Year + ") by " + b.Name 
	return fmt.Sprintf("%s (%d) by %s", b.Title, b.Year, b.Name)
}

// Checkout takes one copy off the shelf.
//
// It has a pointer receiver: it must change the book it is called on.
//
// TODO (task 3):
//   - Return ErrNoCopies if there are no copies left.
//   - Otherwise take one copy off and return nil.
func (b *Book) Checkout() error {
	if b.Copies == 0 {
		return ErrNoCopies
	}
	b.Copies--
	return nil
}

// Return puts one copy back on the shelf.
//
// TODO (task 3)
func (b *Book) Return() {
	b.Copies++
}
