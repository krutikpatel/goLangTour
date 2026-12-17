package main

import "errors"

// MonthlyCounts counts books per month. Index 0 is January, 11 is December.
//
// It is an array, not a slice: its length is part of its type, and
// assigning it copies all 12 numbers.
type MonthlyCounts [12]int

// Record adds n to the count for month (1 to 12).
//
// TODO (task 9):
//   - Return an error if month is outside 1 to 12, or n is negative.
//   - Otherwise add n at index month-1.
//
// Question: why does Record need a pointer receiver when Total does not?
func (m *MonthlyCounts) Record(month, n int) error {
	return errors.New("Record: not implemented")
}

// Total returns the sum of all 12 months.
//
// TODO (task 9): use a for ... range loop.
func (m MonthlyCounts) Total() int {
	return 0
}

// Busiest returns the month (1 to 12) with the highest count, and that
// count. On a tie the earlier month wins. All zeros returns (1, 0).
//
// TODO (task 9)
func (m MonthlyCounts) Busiest() (month, count int) {
	return 0, 0
}

// Filter returns the books for which keep returns true, in order.
//
// keep is a function value: Filter does not know what it checks.
//
// TODO (task 10)
func Filter(books []Book, keep func(Book) bool) []Book {
	return nil
}

// Map calls f on every book and returns the results, in order.
//
// TODO (task 10): the result has the same length as books, so make it
// with that length up front.
func Map(books []Book, f func(Book) string) []string {
	return nil
}

// PublishedBefore returns a function that reports whether a book came out
// before year. The function it returns is a closure: it remembers year.
//
// Use it as Filter(books, PublishedBefore(2000)).
//
// TODO (task 11)
func PublishedBefore(year int) func(Book) bool {
	return func(b Book) bool {
		return false
	}
}

// TotalCopies adds up Copies across all the books given.
//
// TODO (task 11): this is variadic. Call it as TotalCopies(b1, b2) or
// TotalCopies(books...).
func TotalCopies(books ...Book) int {
	return 0
}
