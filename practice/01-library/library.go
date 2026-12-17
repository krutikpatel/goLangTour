package main

import (
	"errors"
	"slices"
	"sort"
)

// ErrNotFound is returned when no book has the given title.
var ErrNotFound = errors.New("book not found")

// Library holds books in a slice, and counts how many arrived each month.
type Library struct {
	Name  string
	books []Book // This is slices because no size specified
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
// TODO (task 5):
//   - Record len(books) in l.added for that month. Return its error, if any,
//     before adding anything.
//   - Append all the books to l.books in one append call.
func (l *Library) Add(month int, books ...Book) error { //we could do books []Book too, meaning slice
	/*
		err := l.added.Record(month, len(books))
		if err != nil {
			return err;
		}
	*/
	//better convention to keep err scoped to if
	if err := l.added.Record(month, len(books)); err != nil { //assign and check combined
		return err
	}

	l.books = append(l.books, books...) // when we want to append more thatn 1 elem, append's second are is usually sliceName... , to add them as individual elements. use books... to append every element of books
	return nil
}

// Len returns how many different titles the library holds.
//
// TODO (task 5)
func (l *Library) Len() int {
	return len(l.books)
}

// Books returns the library's books.
//
// It must return a copy: changing the returned slice must not change the
// library.
//
// TODO (task 6): use make and copy.
func (l *Library) Books() []Book {
	copyOfBooks := make([]Book, len(l.books))
	copy(copyOfBooks, l.books)
	return copyOfBooks
}

// Find returns a pointer to the stored book with that title, so that the
// caller can check it out. It returns false if there is no such book.
//
// TODO (task 7): return &l.books[i], not a pointer to a loop variable.
// Think about why.
func (l *Library) Find(title string) (*Book, bool) {
	/*
		for _,v := range l.books {
			if title == v.Title {
				return v, true
			}
		}
	*/
	/* Lesson:
	The main habit: if you need to change an element or point to it, loop by index. Use the value from range only for reading.
	*/
	for i := range l.books {
		if l.books[i].Title == title {
			return &l.books[i], true
		}
	}
	return nil, false
}

// FindByAuthor returns the books written by the named author, in shelf
// order. It returns an empty (nil) slice if there are none.
//
// TODO (task 7)
func (l *Library) FindByAuthor(name string) []Book {
	var ret []Book
	for i := range l.books {
		if l.books[i].Name == name {
			ret = append(ret, l.books[i])
		}
	}

	return ret
}

// Remove takes the book with that title off the shelf, keeping the other
// books in order. It returns ErrNotFound if there is no such book.
//
// TODO (task 8): use append(l.books[:i], l.books[i+1:]...).
func (l *Library) Remove(title string) error {
	for i := range l.books {
		if l.books[i].Title == title {
			//l.books = append(l.books[:i], l.books[i+1:]...)
			l.books = slices.Delete(l.books, i, i+1) // removes index i up to, not including, i+1
			return nil
		}
	}
	return ErrNotFound
}

// SortByYear orders the shelf from oldest to newest. Books from the same
// year keep their current order.
//
// TODO (task 9): use sort.SliceStable, passing a function literal as the
// "less" function.
func (l *Library) SortByYear() {
	sort.SliceStable(l.books, func(i, j int) bool {
		return l.books[i].Year < l.books[j].Year
	})
}

// Stats returns the monthly arrival counts.
//
// MonthlyCounts is an array, so this returns a copy. That is safe without
// any copy call. Compare it with Books.
func (l *Library) Stats() MonthlyCounts {
	return l.added
}
