package main

import (
	"fmt"
)

// MonthlyCounts counts books per month. Index 0 is January, 11 is December.
//
// It is an array, not a slice: its length is part of its type, and
// assigning it copies all 12 numbers.
type MonthlyCounts [12]int

// Record adds n to the count for month (1 to 12).
//
// TODO (task 4):
//   - Return an error if month is outside 1 to 12, or n is negative.
//   - Otherwise add n at index month-1.
//
// Question: why does Record need a pointer receiver when Total does not?
func (m *MonthlyCounts) Record(month, n int) error {
	if month <= 0 || month > 12 {
		//return errors.New("Invalid month val %d", month) --> error.New only takes 1 arg
		return fmt.Errorf("invalid month: %d", month)
	}
	if n < 0 {
		return fmt.Errorf("negative count: %d", n)
	}
	m[month-1] += n
	return nil
}

// Total returns the sum of all 12 months.
//
// TODO (task 4): use a for ... range loop.
func (m MonthlyCounts) Total() int {
	var ret int
	/*
		for i:=0;i<12;i++ {
			ret+=m[i]
		}
	*/
	for _, v := range m {
		ret += v
	}
	return ret
}

// Busiest returns the month (1 to 12) with the highest count, and that
// count. On a tie the earlier month wins. All zeros returns (1, 0).
//
// TODO (task 4)
func (m MonthlyCounts) Busiest() (month, count int) { // return vars are declared already, so just use them
	month, count = 1, 0
	for i, n := range m {
		if n > count {
			month, count = i+1, n
		}
	}
	return month, count
}

// Filter returns the books for which keep returns true, in order.
//
// keep is a function value: Filter does not know what it checks.
//
// TODO (task 10)
func Filter(books []Book, keep func(Book) bool) []Book {
	var filteredbooks []Book
	for _, b := range books {
		if keep(b) {
			filteredbooks = append(filteredbooks, b)
		}
	}
	return filteredbooks
}

// Map calls f on every book and returns the results, in order.
//
// TODO (task 10): the result has the same length as books, so make it
// with that length up front.
func Map(books []Book, f func(Book) string) []string {
	// var ret [len(books)]string // won't compile. An array's size must be a constant known at compile time, and len(books) is only known when the program runs.
	ret := make([]string, len(books)) //create slice of same length, not array
	for i, b := range books {
		ret[i] = f(b)
	}
	return ret
}

// PublishedBefore returns a function that reports whether a book came out
// before year. The function it returns is a closure: it remembers year.
//
// Use it as Filter(books, PublishedBefore(2000)).
//
// TODO (task 11)
func PublishedBefore(year int) func(Book) bool {
	return func(b Book) bool {
		return b.Year < year
	}
}

// TotalCopies adds up Copies across all the books given.
//
// TODO (task 11): this is variadic. Call it as TotalCopies(b1, b2) or
// TotalCopies(books...).
func TotalCopies(books ...Book) int {
	total := 0
	for _, b := range books { //Lesson : iterating over ...Book
		total += b.Copies
	}
	return total
}
