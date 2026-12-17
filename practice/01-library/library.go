package main

import "errors"

// ErrNotFound is returned when no book has the given title.
var ErrNotFound = errors.New("book not found")

// Library holds books in a slice, and counts how many arrived each month.
type Library struct {
	Name  string
	books []Book
	added MonthlyCounts
}

// NewLibrary returns an empty library.
func NewLibrary(name string) *Library {
	return &Library{Name: name}
}

// Add puts one or more books on the shelf. month is 1 (January) to 12
// (December) and records when they arrived.
//
// Add is variadic: call it as lib.Add(3, b1, b2) or lib.Add(3, books...).
//
// TODO (task 4):
//   - Record len(books) in l.added for that month. Return its error, if any,
//     before adding anything.
//   - Append all the books to l.books in one append call.
func (l *Library) Add(month int, books ...Book) error {
	return errors.New("Add: not implemented")
}

// Len returns how many different titles the library holds.
//
// TODO (task 4)
func (l *Library) Len() int {
	return 0
}

// Books returns the library's books.
//
// It must return a copy: changing the returned slice must not change the
// library.
//
// TODO (task 5): use make and copy.
func (l *Library) Books() []Book {
	return nil
}

// Find returns a pointer to the stored book with that title, so that the
// caller can check it out. It returns false if there is no such book.
//
// TODO (task 6): return &l.books[i], not a pointer to a loop variable.
// Think about why.
func (l *Library) Find(title string) (*Book, bool) {
	return nil, false
}

// FindByAuthor returns the books written by the named author, in shelf
// order. It returns an empty (nil) slice if there are none.
//
// TODO (task 6)
func (l *Library) FindByAuthor(name string) []Book {
	return nil
}

// Remove takes the book with that title off the shelf, keeping the other
// books in order. It returns ErrNotFound if there is no such book.
//
// TODO (task 7): use append(l.books[:i], l.books[i+1:]...).
func (l *Library) Remove(title string) error {
	return errors.New("Remove: not implemented")
}

// SortByYear orders the shelf from oldest to newest. Books from the same
// year keep their current order.
//
// TODO (task 8): use sort.SliceStable, passing a function literal as the
// "less" function.
func (l *Library) SortByYear() {
}

// Stats returns the monthly arrival counts.
//
// MonthlyCounts is an array, so this returns a copy. That is safe without
// any copy call. Compare it with Books.
func (l *Library) Stats() MonthlyCounts {
	return l.added
}
