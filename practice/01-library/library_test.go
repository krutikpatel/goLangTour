package main

import (
	"errors"
	"reflect"
	"testing"
)

// Run with: go test ./practice/01-library
// Run one task's tests with, for example: go test ./practice/01-library -run Task5 -v
//
// Each TestTaskN uses only code from tasks 1 to N, so you can work in order.

var (
	pike = Author{Name: "Rob Pike", Country: "Canada"}
	tolk = Author{Name: "J.R.R. Tolkien", Country: "UK"}
)

func mustBook(t *testing.T, title string, a Author, year, copies int) Book {
	t.Helper()
	b, err := NewBook(title, a, year, copies)
	if err != nil {
		t.Fatalf("NewBook(%q): unexpected error %v", title, err)
	}
	return b
}

func titles(books []Book) []string {
	var out []string
	for _, b := range books {
		out = append(out, b.Title)
	}
	return out
}

// newTestLibrary returns a library with: Hobbit (1937), Go (2015),
// Silmarillion (1977), added in months 1, 1 and 5.
func newTestLibrary(t *testing.T) *Library {
	t.Helper()
	lib := NewLibrary("test")
	if err := lib.Add(1, mustBook(t, "The Hobbit", tolk, 1937, 2), mustBook(t, "Go", pike, 2015, 1)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := lib.Add(5, mustBook(t, "The Silmarillion", tolk, 1977, 1)); err != nil {
		t.Fatalf("Add: %v", err)
	}
	return lib
}

func TestTask1NewBook(t *testing.T) {
	b, err := NewBook("Go", pike, 2015, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := Book{Author: pike, Title: "Go", Year: 2015, Copies: 2}
	if b != want {
		t.Errorf("got %+v, want %+v", b, want)
	}
	if b.Name != "Rob Pike" {
		t.Errorf("promoted field b.Name = %q, want %q", b.Name, "Rob Pike")
	}
	if _, err := NewBook("", pike, 2015, 1); err == nil {
		t.Error("empty title: want an error, got nil")
	}
	if _, err := NewBook("Go", pike, 2015, -1); err == nil {
		t.Error("negative copies: want an error, got nil")
	}
}

func TestTask2String(t *testing.T) {
	b := Book{Author: pike, Title: "Go", Year: 2015}
	if got, want := b.String(), "Go (2015) by Rob Pike"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTask3CheckoutReturn(t *testing.T) {
	b := Book{Title: "Go", Copies: 1}
	if err := b.Checkout(); err != nil {
		t.Fatalf("first checkout: unexpected error %v", err)
	}
	if b.Copies != 0 {
		t.Errorf("after checkout Copies = %d, want 0", b.Copies)
	}
	if err := b.Checkout(); !errors.Is(err, ErrNoCopies) {
		t.Errorf("second checkout: got %v, want ErrNoCopies", err)
	}
	b.Return()
	if b.Copies != 1 {
		t.Errorf("after return Copies = %d, want 1", b.Copies)
	}
}

func TestTask4MonthlyCounts(t *testing.T) {
	var m MonthlyCounts
	if err := m.Record(3, 2); err != nil {
		t.Fatalf("Record: %v", err)
	}
	if err := m.Record(12, 5); err != nil {
		t.Fatalf("Record: %v", err)
	}
	for _, bad := range [][2]int{{0, 1}, {13, 1}, {4, -1}} {
		if err := m.Record(bad[0], bad[1]); err == nil {
			t.Errorf("Record(%d, %d): want an error", bad[0], bad[1])
		}
	}
	if m[2] != 2 || m[11] != 5 {
		t.Errorf("counts = %v, want 2 at index 2 and 5 at index 11", m)
	}
	if m.Total() != 7 {
		t.Errorf("Total = %d, want 7", m.Total())
	}
	if month, count := m.Busiest(); month != 12 || count != 5 {
		t.Errorf("Busiest = (%d, %d), want (12, 5)", month, count)
	}
	var zero MonthlyCounts
	if month, count := zero.Busiest(); month != 1 || count != 0 {
		t.Errorf("Busiest of all zeros = (%d, %d), want (1, 0)", month, count)
	}

	// Arrays are values: a copy does not share storage.
	snapshot := m
	snapshot.Record(1, 100)
	if m[0] != 0 {
		t.Error("changing a copy changed the original")
	}
}

func TestTask5AddLen(t *testing.T) {
	lib := newTestLibrary(t)
	if lib.Len() != 3 {
		t.Errorf("Len = %d, want 3", lib.Len())
	}
	// Add records arrivals with MonthlyCounts from task 4.
	if stats := lib.Stats(); stats[0] != 2 || stats[4] != 1 || stats.Total() != 3 {
		t.Errorf("library stats = %v, want 2 in January and 1 in May", stats)
	}
	if err := lib.Add(13, Book{Title: "Bad month"}); err == nil {
		t.Error("Add with month 13: want an error, got nil")
	}
	if lib.Len() != 3 {
		t.Errorf("after a failed Add, Len = %d, want 3", lib.Len())
	}
	// Adding a whole slice with "..."
	more := []Book{{Title: "A"}, {Title: "B"}}
	if err := lib.Add(2, more...); err != nil {
		t.Fatalf("Add(more...): %v", err)
	}
	if lib.Len() != 5 {
		t.Errorf("Len = %d, want 5", lib.Len())
	}
}

func TestTask6BooksReturnsCopy(t *testing.T) {
	lib := newTestLibrary(t)
	got := lib.Books()
	if want := []string{"The Hobbit", "Go", "The Silmarillion"}; !reflect.DeepEqual(titles(got), want) {
		t.Fatalf("Books titles = %v, want %v", titles(got), want)
	}
	got[0].Title = "Changed"
	if lib.Books()[0].Title != "The Hobbit" {
		t.Error("changing the slice from Books changed the library: return a copy")
	}
}

func TestTask7Find(t *testing.T) {
	lib := newTestLibrary(t)
	b, ok := lib.Find("The Hobbit")
	if !ok || b == nil {
		t.Fatal(`Find("The Hobbit"): not found`)
	}
	if err := b.Checkout(); err != nil {
		t.Fatalf("Checkout: %v", err)
	}
	if again, _ := lib.Find("The Hobbit"); again.Copies != 1 {
		t.Errorf("Copies in library = %d, want 1: Find must point into the library's slice", again.Copies)
	}
	if _, ok := lib.Find("Missing"); ok {
		t.Error(`Find("Missing"): want false`)
	}

	got := titles(lib.FindByAuthor("J.R.R. Tolkien"))
	if want := []string{"The Hobbit", "The Silmarillion"}; !reflect.DeepEqual(got, want) {
		t.Errorf("FindByAuthor = %v, want %v", got, want)
	}
	if got := lib.FindByAuthor("Nobody"); len(got) != 0 {
		t.Errorf("FindByAuthor(Nobody) = %v, want empty", got)
	}
}

func TestTask8Remove(t *testing.T) {
	lib := newTestLibrary(t)
	if err := lib.Remove("Go"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if want := []string{"The Hobbit", "The Silmarillion"}; !reflect.DeepEqual(titles(lib.Books()), want) {
		t.Errorf("after Remove, titles = %v, want %v", titles(lib.Books()), want)
	}
	if err := lib.Remove("Go"); !errors.Is(err, ErrNotFound) {
		t.Errorf("removing twice: got %v, want ErrNotFound", err)
	}
}

func TestTask9SortByYear(t *testing.T) {
	lib := newTestLibrary(t)
	if err := lib.Add(6, Book{Title: "Same Year", Year: 1937}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	lib.SortByYear()
	want := []string{"The Hobbit", "Same Year", "The Silmarillion", "Go"}
	if got := titles(lib.Books()); !reflect.DeepEqual(got, want) {
		t.Errorf("sorted titles = %v, want %v", got, want)
	}
}

func TestTask10FilterMap(t *testing.T) {
	books := newTestLibrary(t).Books()
	tolkien := Filter(books, func(b Book) bool { return b.Country == "UK" })
	if want := []string{"The Hobbit", "The Silmarillion"}; !reflect.DeepEqual(titles(tolkien), want) {
		t.Errorf("Filter = %v, want %v", titles(tolkien), want)
	}
	got := Map(books, func(b Book) string { return b.Title })
	if want := []string{"The Hobbit", "Go", "The Silmarillion"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Map = %v, want %v", got, want)
	}
}

func TestTask11ClosuresVariadic(t *testing.T) {
	before1950 := PublishedBefore(1950)
	if !before1950(Book{Year: 1937}) || before1950(Book{Year: 1950}) {
		t.Error("PublishedBefore(1950) gave the wrong answer for 1937 or 1950")
	}
	books := newTestLibrary(t).Books()
	if got := titles(Filter(books, PublishedBefore(2000))); !reflect.DeepEqual(got, []string{"The Hobbit", "The Silmarillion"}) {
		t.Errorf("Filter(PublishedBefore(2000)) = %v", got)
	}
	if got := TotalCopies(books...); got != 4 {
		t.Errorf("TotalCopies(books...) = %d, want 4", got)
	}
	if got := TotalCopies(); got != 0 {
		t.Errorf("TotalCopies() = %d, want 0", got)
	}
}
