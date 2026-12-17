// Library is a practice exercise on arrays, slices, structs and functions.
//
// Fill in the TODOs in book.go, library.go and stats.go, then run:
//
//	go test ./practice/01-library
//	go run ./practice/01-library
//
// main.go is already complete: you do not need to change it.
package main

import (
	"fmt"
	"strings"
)

func main() {
	lib := NewLibrary("Gopher Library")

	donovan := Author{Name: "Alan Donovan", Country: "USA"}
	knuth := Author{Name: "Donald Knuth", Country: "USA"}
	kernighan := Author{Name: "Brian Kernighan", Country: "Canada"}

	// Build some books. NewBook returns a Book and an error.
	type input struct {
		title  string
		author Author
		year   int
		copies int
		month  int
	}
	inputs := []input{
		{"The Go Programming Language", donovan, 2015, 3, 1},
		{"The Art of Computer Programming", knuth, 1968, 1, 1},
		{"The C Programming Language", kernighan, 1978, 2, 3},
		{"The Practice of Programming", kernighan, 1999, 0, 3},
		{"", knuth, 1984, 1, 3}, // invalid: no title
		{"Literate Programming", knuth, 1992, 2, 7},
	}
	for _, in := range inputs {
		b, err := NewBook(in.title, in.author, in.year, in.copies)
		if err != nil {
			fmt.Println("skip:", err)
			continue
		}
		if err := lib.Add(in.month, b); err != nil {
			fmt.Println("add:", err)
		}
	}
	fmt.Printf("%s holds %d books\n", lib.Name, lib.Len())

	section("Shelf")
	printBooks(lib.Books())

	section("Sorted by year")
	lib.SortByYear()
	printBooks(lib.Books())

	section("By Donald Knuth")
	printBooks(lib.FindByAuthor("Donald Knuth"))

	section("Checkout")
	if b, ok := lib.Find("The Go Programming Language"); ok {
		for i := 0; i < 4; i++ {
			if err := b.Checkout(); err != nil {
				fmt.Println("checkout:", err)
			}
		}
		b.Return()
		fmt.Println("copies left:", b.Copies)
	} else {
		fmt.Println("not found")
	}

	section("Remove")
	if err := lib.Remove("The C Programming Language"); err != nil {
		fmt.Println("remove:", err)
	}
	if err := lib.Remove("Missing Book"); err != nil {
		fmt.Println("remove:", err)
	}
	printBooks(lib.Books())

	section("Functions as values")
	books := lib.Books()
	old := Filter(books, PublishedBefore(1990))
	fmt.Println("before 1990:", strings.Join(Map(old, func(b Book) string { return b.Title }), ", "))
	fmt.Println("authors:", strings.Join(Map(books, func(b Book) string { return b.Name }), ", "))
	fmt.Println("copies on shelf:", TotalCopies(books...))

	section("Monthly stats")
	stats := lib.Stats()
	month, count := stats.Busiest()
	fmt.Println("per month:", stats)
	fmt.Println("total:", stats.Total())
	fmt.Printf("busiest: month %d with %d books\n", month, count)
}

func section(name string) {
	fmt.Printf("\n== %s ==\n", name)
}

func printBooks(books []Book) {
	if len(books) == 0 {
		fmt.Println("(none)")
		return
	}
	for _, b := range books {
		fmt.Printf("  %v, %d copies\n", b, b.Copies)
	}
}
