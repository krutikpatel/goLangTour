# Practice 1: Library inventory

*Arrays, slices, structs and functions, all in one small program.*

You will finish a tiny library system: books on a shelf, checkouts, searches, sorting, and monthly stats. The code is split across files the way a real Go package is:

| File | What it holds | Topics |
|---|---|---|
| `book.go` | `Author` and `Book` structs, `NewBook`, `String`, `Checkout`, `Return` | structs, embedding, value vs pointer receivers, errors |
| `library.go` | `Library` with a `[]Book` slice: add, find, remove, sort | slices, `append`, `copy`, pointers into a slice, variadic args |
| `stats.go` | `MonthlyCounts [12]int`, plus `Filter`, `Map`, `PublishedBefore`, `TotalCopies` | arrays, functions as values, closures |
| `main.go` | Wires it all together. **Already complete, don't change it.** | |
| `library_test.go` | One test per task. **Don't change it.** | |

All files are in `package main`, so they can use each other's types and functions with no imports.

## Learning objectives

By the end of this exercise you will be able to:

- **Arrays:** declare a fixed-size array type (`[12]int`), index and range over it, and explain why assigning or returning an array copies it.
- **Slices:** grow a slice with `append` (including `append(s, other...)`), return a safe copy with `make` and `copy`, remove an element with `append(s[:i], s[i+1:]...)`, and explain how `len`, `cap` and a shared backing array behave.
- **Pointers into slices:** return `&s[i]` so callers can change the stored element, and explain why a pointer to a `range` variable does not work.
- **Structs:** build structs with literals, embed one struct in another and use its promoted fields, and choose between value and pointer receivers.
- **Functions:** return multiple values including an `error`, write variadic functions, pass functions as arguments (`Filter`, `Map`, `sort.SliceStable`), and return closures that capture variables.
- **Code organisation:** split one package across several files and check your work with `go test`.

## How to work

From the repo root:

```sh
go test ./practice/01-library                  # all tasks
go test ./practice/01-library -run Task3 -v    # just task 3
go run ./practice/01-library                   # the full program
```

Every test fails at first. Work through the tasks in order. Each `// TODO (task N)` comment in the code says what to do, and `TestTaskN...` checks it. You are done when `go test` prints `ok` and `go run` prints the output at the bottom of this page.

There are no solutions in this repo, on purpose.

## Tasks

### Structs (`book.go`)

1. **`NewBook`**: validate the input and return a `Book` built with a struct literal. Return an error (`errors.New`) for an empty title or negative copies. Note how `Author` is embedded: the test reads `b.Name` directly.
2. **`String`**: return `Title (Year) by Name` with `fmt.Sprintf`. Because `Book` now has a `String() string` method, `fmt.Println(b)` uses it.
3. **`Checkout` and `Return`**: change `Copies`. Return `ErrNoCopies` when none are left. Try changing `Checkout` to a value receiver `(b Book)` and run the test: why does it fail?

### Slices (`library.go`)

4. **`Add` and `Len`**: append every book in one `append(l.books, books...)` call. Record the month first so that a bad month adds nothing.
5. **`Books`**: return a *copy* with `make` and `copy`. If you return `l.books` directly, the test changes your library through the returned slice. Slices share their backing array.
6. **`Find` and `FindByAuthor`**: `Find` must return `&l.books[i]`. With `for _, b := range l.books { return &b, true }` you return a pointer to a copy, and a checkout would not reach the library.
7. **`Remove`**: cut one element out with `append(l.books[:i], l.books[i+1:]...)`. Afterwards print `len` and `cap` of `l.books`: the length drops, the capacity does not.
8. **`SortByYear`**: call `sort.SliceStable` with a function literal `func(i, j int) bool`. That literal is a closure over `l.books`.

### Arrays and functions (`stats.go`)

9. **`MonthlyCounts`**: `Record`, `Total` and `Busiest` on a `[12]int`. The test copies the array (`snapshot := m`) and checks the original did not change. Answer the question in the comment: why does `Record` need a pointer receiver?
10. **`Filter` and `Map`**: take a function as an argument. In `Map`, make the result with `make([]string, len(books))` and assign by index instead of appending.
11. **`PublishedBefore` and `TotalCopies`**: return a closure that remembers `year`, and add up a variadic `...Book`.

## Expected output

When everything passes, `go run ./practice/01-library` prints:

```text
skip: title is empty
Gopher Library holds 5 books

== Shelf ==
  The Go Programming Language (2015) by Alan Donovan, 3 copies
  The Art of Computer Programming (1968) by Donald Knuth, 1 copies
  The C Programming Language (1978) by Brian Kernighan, 2 copies
  The Practice of Programming (1999) by Brian Kernighan, 0 copies
  Literate Programming (1992) by Donald Knuth, 2 copies

== Sorted by year ==
  The Art of Computer Programming (1968) by Donald Knuth, 1 copies
  The C Programming Language (1978) by Brian Kernighan, 2 copies
  Literate Programming (1992) by Donald Knuth, 2 copies
  The Practice of Programming (1999) by Brian Kernighan, 0 copies
  The Go Programming Language (2015) by Alan Donovan, 3 copies

== By Donald Knuth ==
  The Art of Computer Programming (1968) by Donald Knuth, 1 copies
  Literate Programming (1992) by Donald Knuth, 2 copies

== Checkout ==
checkout: no copies left
copies left: 1

== Remove ==
remove: book not found
  The Art of Computer Programming (1968) by Donald Knuth, 1 copies
  Literate Programming (1992) by Donald Knuth, 2 copies
  The Practice of Programming (1999) by Brian Kernighan, 0 copies
  The Go Programming Language (2015) by Alan Donovan, 1 copies

== Functions as values ==
before 1990: The Art of Computer Programming
authors: Donald Knuth, Donald Knuth, Brian Kernighan, Alan Donovan
copies on shelf: 4

== Monthly stats ==
per month: [2 0 2 0 0 0 1 0 0 0 0 0]
total: 5
busiest: month 1 with 2 books
```

Your error messages for `NewBook` may differ; the rest should match exactly.

## Stretch goals

- Add a `Tags []string` field to `Book`. What happens to `b != want` in the test, and why? (Hint: slices are not comparable.)
- Write `func Reduce(books []Book, start int, f func(int, Book) int) int` and rebuild `TotalCopies` with it.
- Make `Map` generic: `func Map[T, U any](in []T, f func(T) U) []U`.
