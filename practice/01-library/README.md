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

By the end of this exercise you will be able to do each of the things below. Every objective has a short explanation and a small example to revise from. The examples use their own little types (scores, players, tasks), so they show the idea without giving away the tasks.

### 1. Arrays

Declare a fixed-size array type (`[12]int`), index and range over it, and explain why assigning or returning an array copies it.

The length is part of an array's type: `[3]int` and `[4]int` are different types. An array is a **value**, so `b := a` copies every element, and so does passing it to a function or a value receiver.

```go
type Week [7]int // hours worked, Monday to Sunday

var w Week    // all 7 entries start at 0
w[0] = 8      // index from 0 to len(w)-1
w[4] = 6

for day, hours := range w {
	fmt.Println(day, hours) // 0 8, 1 0, ... 4 6, ...
}

copyOfW := w      // copies all 7 numbers
copyOfW[0] = 99
fmt.Println(w[0]) // 8: the original did not change

func (w *Week) Add(day, hours int) { w[day] += hours } // pointer receiver: changes the original
```

Remember: to change an array inside a method, use a pointer receiver.

### 2. Slices

Grow a slice with `append` (including `append(s, other...)`), return a safe copy with `make` and `copy`, remove an element with `append(s[:i], s[i+1:]...)`, and explain how `len`, `cap` and a shared backing array behave.

A slice is a small header: a pointer to a backing array, a length and a capacity. Slicing or assigning a slice shares that array, so a change through one slice shows through the other.

```go
var scores []int                  // nil slice: len 0, cap 0, ready to use
scores = append(scores, 10, 20)   // [10 20]
more := []int{30, 40}
scores = append(scores, more...)  // [10 20 30 40]: "..." spreads a slice

alias := scores                   // shares the backing array
alias[0] = 99
fmt.Println(scores[0])            // 99: same array

safe := make([]int, len(scores))  // new array of the same length
copy(safe, scores)                // copy the elements across
safe[0] = 1
fmt.Println(scores[0])            // still 99: safe has its own array

i := 1
scores = append(scores[:i], scores[i+1:]...) // remove index 1, keep order
fmt.Println(scores, len(scores), cap(scores)) // [99 30 40] 3 4
```

Remember: always assign the result of `append`, and removing an element lowers `len` but not `cap`.

### 3. Pointers into slices

Return `&s[i]` so callers can change the stored element, and explain why a pointer to a `range` variable does not work.

The `range` variable is a **copy** of the element. A pointer to it points at the copy, not into the slice. Take the address of the slice element itself.

```go
type Player struct {
	Name  string
	Score int
}

players := []Player{{"Ann", 1}, {"Bo", 2}}

for _, p := range players {
	p.Score++ // changes the copy only
}
fmt.Println(players[0].Score) // 1

for i := range players {
	players[i].Score++ // changes the stored element
}
fmt.Println(players[0].Score) // 2

func findPlayer(ps []Player, name string) (*Player, bool) {
	for i := range ps {
		if ps[i].Name == name {
			return &ps[i], true // points into the slice
		}
	}
	return nil, false
}

if p, ok := findPlayer(players, "Bo"); ok {
	p.Score = 100 // players[1].Score is now 100
}
```

Remember: `&s[i]` reaches the slice; `&v` from `range` does not.

### 4. Structs

Build structs with literals, embed one struct in another and use its promoted fields, and choose between value and pointer receivers.

A struct literal names its fields; fields you leave out get their zero value. An embedded struct's fields and methods are **promoted**, so you can use them as if they were declared on the outer struct.

```go
type Address struct {
	City string
}

type Shop struct {
	Address        // embedded: no field name, just the type
	Name    string
	Visits  int
}

s := Shop{Address: Address{City: "Pune"}, Name: "Corner"} // Visits is 0
fmt.Println(s.City) // "Pune": promoted from s.Address.City

func (s Shop) Label() string { return s.Name + " in " + s.City } // value receiver: reads a copy
func (s *Shop) Visit()       { s.Visits++ }                      // pointer receiver: changes s

s.Visit()             // Go writes (&s).Visit() for you
fmt.Println(s.Visits) // 1
```

Remember: use a pointer receiver when the method must change the struct; a value receiver for small, read-only methods.

### 5. Functions

Return multiple values including an `error`, write variadic functions, pass functions as arguments (`Filter`, `Map`, `sort.SliceStable`), and return closures that capture variables.

Functions in Go can return several results, take any number of arguments of one type, and are values you can pass around and return.

```go
// Multiple results: the error comes last, nil means success.
func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

// Variadic: nums is a []int inside the function.
func largest(nums ...int) int {
	best := 0
	for i, n := range nums {
		if i == 0 || n > best {
			best = n
		}
	}
	return best
}
largest(4, 9, 2)        // 9
largest([]int{7, 3}...) // 7: spread a slice with "..."

// A function as an argument: f can be any func(int) int.
func applyTwice(n int, f func(int) int) int {
	return f(f(n))
}
applyTwice(3, func(n int) int { return n * 10 }) // 300

// A closure: the returned function keeps its own count between calls.
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
next := counter()
next() // 1
next() // 2: count lived on after counter() returned

// sort.SliceStable takes a "less" function literal.
words := []string{"ccc", "a", "bb"}
sort.SliceStable(words, func(i, j int) bool { return len(words[i]) < len(words[j]) })
fmt.Println(words) // [a bb ccc]
```

Remember: a function type looks like `func(int) int`, and a closure keeps the variables it uses alive.

### 6. Code organisation

Split one package across several files and check your work with `go test`.

Every `.go` file in a folder starts with the same `package` line, and the files see each other's names with no import. Tests live in `_test.go` files next to the code.

```text
practice/01-library/
  book.go          package main   // type Book, NewBook
  library.go       package main   // uses Book directly, no import
  library_test.go  package main   // func TestTask1(t *testing.T) { ... }
```

```sh
go test ./practice/01-library             # run every test in the folder
go test ./practice/01-library -run Task3  # only tests whose name matches Task3
go vet ./practice/01-library              # catch common mistakes
```

Remember: one folder is one package, and `-run` picks tests by name.

## Task sequence

Do the tasks in this order. Each task needs only Go you have already seen in the [Lessons](#lessons) section and code from earlier tasks: never code from a later one. `TestTaskN` checks task N using only tasks 1 to N.

| # | File | Implement | Goal | Concepts to apply |
|---|---|---|---|---|
| 1 | `book.go` | `NewBook` | Build a valid `Book`, or return an error | struct literals, embedded structs, multiple return values, `errors.New` |
| 2 | `book.go` | `Book.String` | Format a book as `Title (Year) by Name` | value receivers, promoted fields, `fmt.Sprintf`, the `Stringer` interface |
| 3 | `book.go` | `Book.Checkout`, `Book.Return` | Take a copy off the shelf and put it back | pointer receivers, sentinel errors |
| 4 | `stats.go` | `MonthlyCounts.Record`, `Total`, `Busiest` | Count books per month in a fixed array | arrays, indexing, `for ... range`, arrays are values, named results |
| 5 | `library.go` | `Library.Add`, `Library.Len` | Put books on the shelf and record their month | variadic parameters, `append(s, other...)`, `len`, `if err := ...; err != nil` |
| 6 | `library.go` | `Library.Books` | Return the shelf without letting callers change it | `make`, `copy`, shared backing arrays |
| 7 | `library.go` | `Library.Find`, `FindByAuthor` | Look books up by title or author | pointers to slice elements (`&s[i]`), range copies, nil slices |
| 8 | `library.go` | `Library.Remove` | Take one book out, keeping the order | slicing `s[a:b]`, `append(s[:i], s[i+1:]...)`, `len` vs `cap` |
| 9 | `library.go` | `Library.SortByYear` | Sort the shelf oldest first | function literals, closures, `sort.SliceStable` |
| 10 | `stats.go` | `Filter`, `Map` | Apply any rule or transform to a list of books | function types as parameters, preallocating with `make` |
| 11 | `stats.go` | `PublishedBefore`, `TotalCopies` | Build a reusable filter and sum copies | returning closures, calling variadics with `s...` |

## How to work

From the repo root:

```sh
go test ./practice/01-library                  # all tasks
go test ./practice/01-library -run Task5 -v    # just task 5
go run ./practice/01-library                   # the full program
```

Every test fails at first. Work through the tasks in order. Each `// TODO (task N)` comment in the code says what to do, and `TestTaskN...` checks it. You are done when `go test` prints `ok` and `go run` prints the output at the bottom of this page.

No reference solution is provided, on purpose.

## Tasks

### Structs (`book.go`)

1. **`NewBook`**: validate the input and return a `Book` built with a struct literal. Return an error (`errors.New`) for an empty title or negative copies. Note how `Author` is embedded: the test reads `b.Name` directly.
2. **`String`**: return `Title (Year) by Name` with `fmt.Sprintf`. Because `Book` now has a `String() string` method, `fmt.Println(b)` uses it.
3. **`Checkout` and `Return`**: change `Copies`. Return `ErrNoCopies` when none are left. Try changing `Checkout` to a value receiver `(b Book)` and run the test: why does it fail?

### Arrays (`stats.go`)

4. **`MonthlyCounts`**: `Record`, `Total` and `Busiest` on a `[12]int`. The test copies the array (`snapshot := m`) and checks the original did not change. Answer the question in the comment: why does `Record` need a pointer receiver?

### Slices (`library.go`)

5. **`Add` and `Len`**: call `l.added.Record` from task 4 first, so that a bad month adds nothing. Then append every book in one `append(l.books, books...)` call.
6. **`Books`**: return a *copy* with `make` and `copy`. If you return `l.books` directly, the test changes your library through the returned slice. Slices share their backing array.
7. **`Find` and `FindByAuthor`**: `Find` must return `&l.books[i]`. With `for _, b := range l.books { return &b, true }` you return a pointer to a copy, and a checkout would not reach the library.
8. **`Remove`**: cut one element out with `append(l.books[:i], l.books[i+1:]...)`. Afterwards print `len` and `cap` of `l.books`: the length drops, the capacity does not.
9. **`SortByYear`**: call `sort.SliceStable` with a function literal `func(i, j int) bool`. That literal is a closure over `l.books`.

### Functions (`stats.go`)

10. **`Filter` and `Map`**: take a function as an argument. In `Map`, make the result with `make([]string, len(books))` and assign by index instead of appending.
11. **`PublishedBefore` and `TotalCopies`**: return a closure that remembers `year`, and add up a variadic `...Book`.

## Lessons

Everything you need for this exercise, grouped by topic. Use it as a reference while you work, and to revise later.

### Packages and files

- Every `.go` file in a folder starts with the same `package` clause. Files in one package see each other's types, functions and variables with no import.
- `package main` with a `func main()` builds a program. `go run ./path` runs it, and `go test ./path` runs the `_test.go` files in the folder.
- Names that start with a capital letter (`Book`, `NewBook`) are exported, visible outside the package. Lowercase names (`books`, `added`) are private to the package.

### Structs

```go
type Author struct {
	Name    string
	Country string
}

type Book struct {
	Author        // embedded field: its name is Author, its type is Author
	Title  string
	Year   int
	Copies int
}
```

- **Struct literal:** `Book{Author: a, Title: "Go", Year: 2015}`. Fields you leave out get their zero value (`""`, `0`, `nil`, `false`).
- **Embedding:** the embedded struct's fields are *promoted*, so `b.Name` means `b.Author.Name`. Its methods are promoted too.
- **Comparing:** `==` works on structs when every field is comparable. Slices, maps and functions are not comparable, so a struct holding one cannot use `==`.
- **Constructor convention:** a function named `NewX` that builds and checks an `X`, returning `(X, error)` or `*X`.

### Methods and receivers

```go
func (b Book) String() string { ... }  // value receiver: works on a copy
func (b *Book) Checkout() error { ... } // pointer receiver: changes the original
```

- Use a **pointer receiver** when the method must change the receiver, or the struct is large. Use a **value receiver** for small, read-only methods.
- Go takes the address for you: if `b` is a `Book` variable, `b.Checkout()` runs `(&b).Checkout()`.
- A type with a `String() string` method satisfies `fmt.Stringer`, so `fmt.Println` and `%v` print it that way.
- Convention: keep all methods of one type on the same kind of receiver where you can.

### Errors

- `error` is an interface. `nil` means success. Make a simple one with `errors.New("message")` or `fmt.Errorf("bad month %d", m)`.
- Return the error as the **last** value: `func NewBook(...) (Book, error)`. On failure return the zero value plus the error: `return Book{}, err`.
- **Sentinel errors** are package-level variables, such as `var ErrNoCopies = errors.New("no copies left")`. Callers check them with `errors.Is(err, ErrNoCopies)`.
- Idiom: `if err := f(); err != nil { return err }` keeps `err` scoped to the `if`.
- Convention: error strings start lowercase and have no final punctuation.

### Arrays

```go
type MonthlyCounts [12]int // the length is part of the type

var m MonthlyCounts // all 12 entries are 0
m[2] = 5            // index from 0 to len(m)-1; out of range panics
for i, v := range m { ... }
```

- Arrays are **values**: `snapshot := m` copies all 12 numbers, and passing an array to a function or a value receiver copies it too.
- So a method that changes an array type needs a pointer receiver: `func (m *MonthlyCounts) Record(...)`. Inside it, `m[i]` works directly; Go dereferences the pointer for you.
- Returning an array also returns a copy, which is why `Library.Stats` is safe as it is.

### Slices

```go
var s []Book              // nil slice: len 0, cap 0, ready to append to
s = append(s, b1, b2)     // add values
s = append(s, other...)   // add every element of another slice
t := make([]Book, len(s)) // new slice with len(s) zero values
n := copy(t, s)           // copy min(len(t), len(s)) elements; returns n
part := s[1:3]            // elements 1 and 2; shares s's backing array
```

- A slice is a small header: a pointer to a **backing array**, a length `len(s)` and a capacity `cap(s)`.
- Slicing and assigning share the backing array, so a change through one slice shows through the other. Use `make` plus `copy` when the caller must not affect yours.
- `append` writes into spare capacity when there is some, and otherwise allocates a bigger array. Always assign its result: `s = append(s, x)`.
- **Remove element `i`, keeping order:** `s = append(s[:i], s[i+1:]...)`. It shifts later elements left in the same array: `len` drops by one, `cap` stays.
- When you know the final length, allocate once with `make([]T, n)` and assign by index, instead of appending in a loop.
- A nil slice and an empty slice both have `len` 0. Check emptiness with `len(s) == 0`, not `s == nil`.

### Pointers and range

```go
for i, b := range books { ... } // b is a COPY of books[i]
p := &books[i]                  // pointer to the stored element
p.Copies--                      // changes books[i]
```

- Changing `b` inside a `range` loop does not change the slice. Use the index: `books[i].Copies--` or `p := &books[i]`.
- `&b` points to the loop's copy, not into the slice.
- A pointer into a slice stays valid until the slice reallocates on `append`; after that it points to the old array.
- `(*Book)(nil)` is a valid value of type `*Book`; return `nil, false` when nothing is found.

### Functions

```go
func Find(title string) (*Book, bool)             // multiple results
func Busiest() (month, count int) { ...; return } // named results
func TotalCopies(books ...Book) int               // variadic: books is a []Book
TotalCopies(b1, b2)                               // call with values
TotalCopies(all...)                               // or spread a slice
```

- Functions are values. A function type looks like `func(Book) bool`, and you can pass, store and return one.
- A **function literal** is an anonymous function: `func(b Book) bool { return b.Year < 2000 }`.
- A **closure** is a function literal that uses variables from the scope around it. It keeps them alive after that scope returns:

```go
func PublishedBefore(year int) func(Book) bool {
	return func(b Book) bool { return b.Year < year } // remembers year
}
```

- **Higher-order functions** take or return functions, such as `Filter(books, keep func(Book) bool)` or `sort.SliceStable(s, less)`.

### Sorting

```go
sort.SliceStable(s, func(i, j int) bool { return s[i].Year < s[j].Year })
```

- `less(i, j)` reports whether element `i` should come before element `j`. The function sorts `s` in place.
- `SliceStable` keeps equal elements in their original order; `sort.Slice` might not.
- Newer alternative (Go 1.21+): `slices.SortStableFunc(s, func(a, b Book) int { return cmp.Compare(a.Year, b.Year) })`.

### Formatting

- `fmt.Sprintf` returns a formatted string: `%s` string, `%d` integer, `%v` any value, `%+v` struct with field names.
- `fmt.Println` adds spaces between values and a newline.

### Testing

- `go test ./practice/01-library` runs every `func TestXxx(t *testing.T)` in the folder's `_test.go` files.
- `-run Task5` runs only tests whose names match; `-v` prints each test and its logs.
- In a test, `t.Errorf` reports a failure and continues; `t.Fatalf` stops that test.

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
