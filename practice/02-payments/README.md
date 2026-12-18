# Practice 2: Payment processor

*Methods and interfaces, with maps and slices along the way.*

You will finish the payment side of a tiny online shop: money that prints itself, three kinds of payment method behind one interface, a processor that charges and refunds, and a report. The code is split across files, and each file builds on the one before:

| File | What it holds | Topics |
|---|---|---|
| `money.go` | `Amount` (cents in an `int64`) with `String` and `Split` | methods on a named type, `fmt.Stringer`, slices |
| `payment.go` | `PaymentMethod`, `Refunder`, `Balancer`, `RefundableMethod`. **Complete, read it first.** | defining interfaces, small interfaces, embedding |
| `errors.go` | Sentinel errors and `InsufficientFundsError` | the `error` interface, custom error types |
| `methods.go` | `Card`, `GiftCard` and `Cash`, which implement the interfaces | pointer vs value receivers, implicit implementation |
| `processor.go` | `Processor` with a `map[string]PaymentMethod` and a `[]Transaction` history | maps of interfaces, comma-ok, type assertions, error wrapping |
| `report.go` | `Describe`, `TotalAvailable`, `WriteReport` | type switches, `io.Writer` |
| `main.go` | A demo checkout. **Already complete, don't change it.** | `errors.As` |
| `payments_test.go` | One test per task. **Don't change it.** | |

All files are in `package main`, so they can use each other's types and functions with no imports.

## Learning objectives

By the end of this exercise you will be able to do each of the things below. Every objective has a short explanation and a small example to revise from. The examples use their own little types (temperatures, batteries, shapes), so they show the idea without giving away the tasks.

### 1. Methods

Declare methods on a struct and on a named non-struct type (`type Amount int64`), and call them through values, pointers and interfaces.

A method is a function with a receiver before its name. Any named type declared in your package can have methods, not only structs.

```go
type Celsius float64 // named type, underlying type float64

func (c Celsius) Fahrenheit() float64 { return float64(c)*9/5 + 32 }

type Room struct {
	Name string
	Temp Celsius
}

func (r Room) Describe() string {
	return fmt.Sprintf("%s: %.1f°F", r.Name, r.Temp.Fahrenheit())
}

c := Celsius(20)
c.Fahrenheit() // 68, called on a value

r := &Room{"Office", 21}
r.Describe()   // "Office: 69.8°F", called through a pointer: Go writes (*r).Describe()
```

Remember: convert between a named type and its underlying type explicitly, as in `float64(c)` and `Celsius(20)`.

### 2. Value vs pointer receivers

Pick a pointer receiver when a method changes its receiver, explain why `Card` with a value receiver would never run out of money, and explain why only `*Card` (not `Card`) then implements an interface.

A value receiver gets a **copy**, so any change it makes is lost when the method returns. A pointer receiver changes the caller's value. Methods with a pointer receiver belong only to the pointer type's method set.

```go
type Battery struct{ charge int }

func (b Battery) DrainCopy()  { b.charge -= 10 } // changes a copy: lost on return
func (b *Battery) Drain()     { b.charge -= 10 } // changes the original

b := Battery{charge: 100}
b.DrainCopy()
fmt.Println(b.charge) // 100: nothing happened
b.Drain()
fmt.Println(b.charge) // 90

type Drainer interface{ Drain() }

var d Drainer = &b // ok: *Battery has Drain
// var d Drainer = b  // compile error: Battery does not implement Drainer
//                    // (method Drain has pointer receiver)
```

Remember: value-receiver methods belong to `T` and `*T`; pointer-receiver methods belong only to `*T`.

### 3. Interfaces

Define an interface, satisfy it implicitly with no `implements` keyword, store different concrete types in one `map` or slice of interface type, and check implementation at compile time with `var _ I = (*T)(nil)`.

An interface lists method signatures. Any type that has those methods implements it, with no declaration. One interface-typed slice or map can hold many concrete types.

```go
type Shape interface {
	Area() float64
}

type Square struct{ Side float64 }
type Circle struct{ R float64 }

func (s Square) Area() float64  { return s.Side * s.Side }
func (c *Circle) Area() float64 { return 3.14 * c.R * c.R }

// Compile-time checks: the build fails if a method is missing.
var _ Shape = Square{}
var _ Shape = (*Circle)(nil)

shapes := map[string]Shape{
	"tile":  Square{2},
	"plate": &Circle{1},
}
for name, s := range shapes {
	fmt.Println(name, s.Area()) // calls the right Area for each type
}
```

Remember: there is no `implements` keyword; having the methods is enough.

### 4. Small interfaces

Design one-method interfaces (`Refunder`, `Balancer`), combine them by embedding, and use the standard ones: `fmt.Stringer`, `error` and `io.Writer`.

Idiomatic Go interfaces are small, often one method, named after the method plus `-er`. Bigger interfaces are built by embedding small ones.

```go
type Opener interface{ Open() error }
type Closer interface{ Close() error }

type OpenCloser interface { // needs both methods
	Opener
	Closer
}

// fmt.Stringer: fmt uses String() when printing.
type Level int

func (l Level) String() string { return fmt.Sprintf("level-%d", int(l)) } // int(l), not l, or it recurses
fmt.Println(Level(3)) // level-3

// io.Writer: write to the screen, a file or a buffer, without knowing which.
func greet(w io.Writer, name string) {
	fmt.Fprintf(w, "hello, %s\n", name)
}
greet(os.Stdout, "Ann") // prints to the terminal
var sb strings.Builder
greet(&sb, "Bo")        // sb.String() == "hello, Bo\n"
```

Remember: accept the smallest interface your function needs.

### 5. Type assertions and type switches

Ask whether a value has extra behaviour with `v, ok := m.(Refunder)`, and read type-specific fields with `switch v := m.(type)`, including the `nil` case.

A type assertion asks "what is really inside this interface?" or "does it also implement this other interface?". A type switch checks several types in turn, and inside each case `v` has that case's type.

```go
var s Shape = &Circle{R: 2}

c, ok := s.(*Circle) // ok == true, c is a *Circle
_, ok = s.(Square)   // ok == false, no panic with the comma-ok form

type Namer interface{ Name() string }
if n, ok := s.(Namer); ok { // does s ALSO have Name()?
	fmt.Println(n.Name())
}

func kind(s Shape) string {
	switch v := s.(type) {
	case Square:
		return fmt.Sprintf("square, side %.0f", v.Side) // v is a Square
	case *Circle:
		return fmt.Sprintf("circle, radius %.0f", v.R) // v is a *Circle
	case nil:
		return "no shape" // s itself is nil
	default:
		return "unknown" // v is still a Shape
	}
}
```

Remember: `x := s.(T)` without `ok` panics when the type is wrong; use the comma-ok form when unsure.

### 6. Errors as values

Return sentinel errors, write a custom error type that carries data, wrap errors with `fmt.Errorf("...%w", err)`, and unwrap them with `errors.Is` and `errors.As`.

`error` is an interface with one method, `Error() string`. A **sentinel** is a fixed error value you compare against. A **custom error type** carries extra data. **Wrapping** adds context while keeping the original error findable.

```go
var ErrNotFound = errors.New("not found") // sentinel

type TooLongError struct{ Max, Got int } // custom type with data

func (e *TooLongError) Error() string {
	return fmt.Sprintf("too long: max %d, got %d", e.Max, e.Got)
}

func save(name string) error {
	if len(name) > 5 {
		return &TooLongError{Max: 5, Got: len(name)}
	}
	return ErrNotFound
}

err := fmt.Errorf("save %q: %w", "gopher-go", save("gopher-go")) // %w wraps
fmt.Println(err) // save "gopher-go": too long: max 5, got 9

var tl *TooLongError
if errors.As(err, &tl) { // finds the *TooLongError inside the wrap
	fmt.Println(tl.Max) // 5
}

err = fmt.Errorf("lookup: %w", save("ann"))
errors.Is(err, ErrNotFound) // true, even though it is wrapped
```

Remember: use `%w` (not `%v`) to wrap, `errors.Is` for sentinels, `errors.As` for error types.

### 7. Nil interfaces

Tell a nil interface value from one that holds a nil pointer.

An interface value has two parts: a type and a value. It is `nil` only when **both** are empty. Putting a nil pointer into it sets the type, so it is no longer `nil`.

```go
var s Shape        // (type: none, value: none)
fmt.Println(s == nil) // true

var c *Circle      // a nil pointer
s = c              // (type: *Circle, value: nil)
fmt.Println(s == nil) // false: the interface has a type
// s.Area()        // panics: Area reads c.R through a nil pointer
```

Remember: a check like `if s == nil` does not catch an interface holding a nil pointer.

### 8. Maps and slices

Make a map before writing to it, use the comma-ok form, sort map keys for stable output, sum into a map, and return a copy of a slice.

A nil map can be read but not written. Reading a missing key gives the zero value; the comma-ok form tells you whether the key was there. Map iteration order is random, so sort the keys when output must be stable.

```go
var broken map[string]int
// broken["a"] = 1           // panic: assignment to entry in nil map

stock := make(map[string]int) // ready to write
stock["apple"] += 3           // missing key reads as 0, so this is 3
stock["pear"] = 1

n, ok := stock["kiwi"]        // n == 0, ok == false: not there

keys := make([]string, 0, len(stock))
for k := range stock {
	keys = append(keys, k)
}
sort.Strings(keys)            // [apple pear], same order every run

log := []string{"a", "b"}
out := make([]string, len(log))
copy(out, log)                // callers can change out without touching log
```

Remember: `make` a map before writing, and never rely on map iteration order.

## How to work

From the repo root:

```sh
go test ./practice/02-payments                  # all tasks
go test ./practice/02-payments -run Task4 -v    # just task 4
go run ./practice/02-payments                   # the demo checkout
```

Start by reading `payment.go`, then do the tasks in order. Each task only uses code from tasks before it, so you never need to look ahead. Each `// TODO (task N)` comment in the code says what to do, and `TestTaskN...` checks it. If you get stuck on syntax, the [Lessons](#lessons) section below has everything you need. You are done when `go test` prints `ok` and `go run` prints the output at the bottom of this page.

Every test fails at first. There are no solutions in this repo, on purpose.

## Task sequence

| # | File | Goal | Concepts to apply | Builds on |
|---|---|---|---|---|
| 1 | `money.go` | `Amount.String` prints cents as `$12.34` | methods on a named type, value receiver, `fmt.Stringer`, `fmt.Sprintf` verbs | none |
| 2 | `money.go` | `Amount.Split` divides a bill fairly | `make` a slice, indexing, `/` and `%` on integers, type conversion | none |
| 3 | `errors.go` | `InsufficientFundsError.Error` | the `error` interface, custom error types, pointer receiver | 1 |
| 4 | `methods.go` | `Card`: `Name`, `Pay`, `Refund`, `Balance` | pointer receivers, unexported fields, returning sentinel and custom errors | 1, 3 |
| 5 | `methods.go` | `GiftCard`: `Name`, `Pay`, `Balance` | implicit interface implementation (no `Refund` means not a `Refunder`) | 1, 3 |
| 6 | `methods.go` | `Cash`: `Name`, `Pay` | value receivers, unnamed receiver, `T` and `*T` method sets | none |
| 7 | `processor.go` | `NewProcessor`, `Register`, `Methods` | `make(map)`, map of interface values, comma-ok lookup, nil interface check, sorting keys | 4, 5, 6 |
| 8 | `processor.go` | `Charge` records a `Transaction` | map lookup, `append`, wrapping errors with `%w` | 7 |
| 9 | `processor.go` | `Refund` a transaction | type assertion `m.(Refunder)`, updating a slice element by index | 8 |
| 10 | `processor.go` | `History` and `TotalsByMethod` | copying a slice, summing into a map, zero value of a missing key | 8, 9 |
| 11 | `report.go` | `Describe` and `TotalAvailable` | type switch with `case nil` and `default`, type assertion to a small interface, variadic args | 4, 5, 6 |
| 12 | `report.go` | `WriteReport` to any `io.Writer` | `io.Writer`, `fmt.Fprintf`, width and alignment verbs, sorted map output | 10 |

## Tasks

### Methods on your own type (`money.go`)

1. **`String`**: format cents as `$12.34`, `$0.05` or `-$1.50`. Once `Amount` has a `String() string` method it implements `fmt.Stringer`, and every `fmt.Println` in the program prints dollars. Watch out: calling `fmt.Sprintf("%v", a)` inside `String` recurses forever.
2. **`Split`**: split a bill into `n` parts that add up exactly: `$10.00` three ways is `[$3.34 $3.33 $3.33]`. Build the result with `make([]Amount, n)`.

### Errors are an interface too (`errors.go`)

3. **`InsufficientFundsError.Error`**: return `card *4242: insufficient funds: need $80.00, have $57.50`. Any type with an `Error() string` method is an `error`. This one has a pointer receiver, so always return `&InsufficientFundsError{...}`.

### Implementing interfaces (`methods.go`)

4. **`Card`**: `Name`, `Pay`, `Refund` and `Balance`, all with pointer receivers. The test pays twice through a `PaymentMethod` variable and checks the card itself changed. Try it: change `Pay` to `func (c Card) Pay(...)`. What does the compiler say about the checks at the top of the file, and why?
5. **`GiftCard`**: `Name`, `Pay` and `Balance`. It has no `Refund`, so it is a `PaymentMethod` and a `Balancer` but not a `Refunder`. Nothing declares that: it follows from which methods exist.
6. **`Cash`**: `Name` and `Pay` with value receivers. With value receivers both `Cash{}` and `&Cash{}` implement `PaymentMethod`; the test tries both.

### A processor built on interfaces (`processor.go`)

7. **`NewProcessor`, `Register` and `Methods`**: make the map (writing to a nil map panics), reject `nil` and duplicate names with the comma-ok form, and return the names sorted. Question: `var c *Card; p.Register(c)` gets past your `m == nil` check. Why? What happens when `Register` then calls `m.Name()`?
8. **`Charge`**: look up the method, call `Pay`, and record a `Transaction` in the history slice. Wrap errors with `%w` so that `main.go` can still find the `*InsufficientFundsError` with `errors.As`.
9. **`Refund`**: only some methods can refund. Ask with `r, ok := m.(Refunder)` and return `ErrNotRefundable` when the answer is no. Mark the transaction through `p.history[i]`, not the range variable.
10. **`History` and `TotalsByMethod`**: return a copy of the slice, and sum the non-refunded charges into a `map[string]Amount`.

### Looking inside interfaces (`report.go`)

11. **`Describe` and `TotalAvailable`**: a type switch reads fields only one concrete type has (`v.Limit` on `*Card`), with a `case nil` and a `default`. `TotalAvailable` adds up every method that is a `Balancer` and skips the rest.
12. **`WriteReport`**: print the history and totals to any `io.Writer` with `fmt.Fprintf`. `main` passes `os.Stdout`, the test passes a `*strings.Builder`, and your function does not need to know which.

## Lessons

Everything you need for this exercise, in one place. Read it before you start, or come back to it later to revise.

### 1. Methods

A method is a function with a *receiver* written before its name. You can declare methods on any named type that is defined in the same package, not only on structs.

```go
type Amount int64                 // named type, underlying type int64

func (a Amount) Cents() int64 {   // value receiver
	return int64(a)
}

a := Amount(1234)
a.Cents()                          // 1234
a + 100                            // still works: Amount supports +, -, <, ==
```

- **Conversion:** `Amount(5)` turns an `int64` (or an untyped constant) into an `Amount`, and `int64(a)` goes back. Go never converts between named types silently: `var n int64 = a` does not compile.
- **Integer maths:** `/` drops the remainder and `%` gives it. `1234 / 100` is `12` and `1234 % 100` is `34`. For negative numbers both keep the sign: `-150 / 100` is `-1` and `-150 % 100` is `-50`, so make the number positive first.

### 2. Value receivers and pointer receivers

```go
func (c Card) Name() string  { ... }  // value receiver: c is a COPY
func (c *Card) Pay(a Amount) error {    // pointer receiver: c points at the original
	c.spent += a                        // changes the caller's Card
	return nil
}
```

- Use a **pointer receiver** when the method changes the receiver, or when the struct is large. A value receiver changes only its copy, and the change is lost when the method returns.
- Use a **value receiver** for small types that never change, like `Amount` or an empty `struct{}`.
- **Convention:** if any method of a type needs a pointer receiver, give all of its methods pointer receivers.
- Go takes the address for you: with `var c Card`, `c.Pay(5)` means `(&c).Pay(5)`, and with `p := &c`, `p.Name()` means `(*p).Name()`.
- A receiver you never use can be left unnamed: `func (Cash) Name() string`.
- **Unexported fields:** a field whose name starts with a lower-case letter (`spent`) is visible only inside its package. Methods are how other code reads or changes it.

### 3. Interfaces

An interface is a set of method signatures. A type *implements* it just by having all those methods. There is no `implements` keyword.

```go
type PaymentMethod interface {
	Name() string
	Pay(amount Amount) error
}

var m PaymentMethod = &Card{...}   // ok: *Card has Name and Pay
m.Pay(500)                          // calls (*Card).Pay
```

- **Method sets:** methods with a value receiver belong to both `T` and `*T`. Methods with a pointer receiver belong only to `*T`. So if `Pay` has a pointer receiver, `&Card{}` is a `PaymentMethod` but `Card{}` is not. If all methods use value receivers, like `Cash`, both `Cash{}` and `&Cash{}` are.
- **Interface values** hold two things: a concrete type and a value of it. One `[]PaymentMethod` or `map[string]PaymentMethod` can hold `*Card`, `*GiftCard` and `Cash` together.
- **Small interfaces** are idiomatic. Name a one-method interface after its method plus `-er`: `Refunder`, `Balancer`, `Stringer`, `Writer`.
- **Embedding** combines interfaces: `type RefundableMethod interface { PaymentMethod; Refunder }` (written on separate lines) needs all three methods.
- **Compile-time check:** `var _ PaymentMethod = (*Card)(nil)` costs nothing at run time and fails to build if `*Card` is missing a method. `_` is the blank identifier: the value is thrown away. See "Compile-time interface checks" below.

#### Compile-time interface checks

Look at the block at the top of `methods.go`:

```go
var (
	_ RefundableMethod = (*Card)(nil)
	_ PaymentMethod    = Cash{}
)
```

Each line assigns a value of your type to a variable of the interface type. Go allows that only if the type has every method the interface needs, so a missing method or a wrong signature becomes a build error right next to the type.

- `_` is the blank identifier: no variable is created, so nothing exists at run time.
- `(*Card)(nil)` is a nil pointer converted to `*Card`. It is the cheapest value of that type: nothing is allocated.
- Use the form that matches how the type is used. `(*Card)(nil)` checks the pointer type `*Card`, whose method set includes the pointer-receiver methods. `Cash{}` checks the value type `Cash`.

**Why bother, if the compiler checks types anyway?** It only checks where a value is actually used as that interface. Because interfaces are satisfied implicitly, a typo such as `Refudn` instead of `Refund` still compiles. The error then shows up somewhere else, or never:

```go
if r, ok := m.(RefundableMethod); ok {
	r.Refund(tx)
} else {
	return ErrNotRefundable   // a typo in Refund lands here, with no compile error
}
```

A runtime type assertion like this one never produces a compile error. The check line is the safety net.

| Add the check when | Skip it when |
|---|---|
| The interface is only tested at run time with `m.(T)` or a type switch (`RefundableMethod`, `Balancer` here) | The type is already passed or returned as that interface in the same package (`Register(NewCard(...))` forces `*Card` to be a `PaymentMethod`) |
| You write a library and users will pass your type as an interface | A test already assigns the type to the interface |
| The interface comes from another package (`fmt.Stringer`, `http.Handler`) and nothing in your package proves it | It is a small private type and the line adds clutter |
| The type is wired up by reflection or a plugin system | |

A good rule: add the line for any interface that nothing else checks at compile time.

### 4. Nil and interfaces

```go
var m PaymentMethod  // nil interface: no type, no value
m == nil             // true
m.Name()             // panic: nil pointer dereference

var c *Card          // nil pointer
m = c                // interface now holds (type *Card, value nil)
m == nil             // FALSE: the interface has a type
```

Check `m == nil` before calling methods on an interface you were given. An interface holding a nil pointer is not `nil`.

### 5. Type assertions and type switches

A type assertion gets at the concrete value, or asks whether the value also implements another interface:

```go
c := m.(*Card)           // panics if m does not hold a *Card
c, ok := m.(*Card)       // comma-ok form: ok is false instead of panicking
r, ok := m.(Refunder)    // does m ALSO have a Refund method?
if ok {
	r.Refund(500)
}
```

A type switch tests several types in turn. Inside each case, `v` has that case's type:

```go
switch v := m.(type) {
case *Card:
	fmt.Println(v.Limit)    // v is a *Card here
case Cash:
	fmt.Println("cash")     // v is a Cash here
case nil:
	fmt.Println("nothing")  // m itself is nil
default:
	fmt.Println(v.Name())   // v is a PaymentMethod here
}
```

Write `case *Card` when the interface holds a pointer. `case Card` would never match it.

### 6. Standard interfaces

| Interface | Method | What uses it |
|---|---|---|
| `fmt.Stringer` | `String() string` | `fmt` prints with it for `%v`, `%s` and `Println` |
| `error` | `Error() string` | every function that can fail |
| `io.Writer` | `Write(p []byte) (n int, err error)` | `fmt.Fprintf`, files, `os.Stdout`, `*strings.Builder`, `*bytes.Buffer` |

- Inside `String`, never format the receiver with `%v` or `%s`: that calls `String` again, forever. Convert it first, for example `int64(a)`.
- A function that takes an `io.Writer` works with the screen, a file, or a string builder in a test, without knowing which.

### 7. Errors

```go
// Sentinel error: one fixed value, compared by identity.
var ErrInvalidAmount = errors.New("amount must be positive")

// Custom error type: carries data.
type InsufficientFundsError struct{ Need, Have Amount }

func (e *InsufficientFundsError) Error() string {
	return fmt.Sprintf("need %s, have %s", e.Need, e.Have)
}

return &InsufficientFundsError{Need: 10, Have: 5}   // pointer, because Error has a pointer receiver
```

- **Wrapping** adds context and keeps the original: `fmt.Errorf("charge %s: %w", name, err)`. Use `%w` (not `%v`) for the error you wrap.
- **`errors.Is(err, ErrInvalidAmount)`** is true if `err` is, or wraps, that sentinel. Prefer it to `err == ErrInvalidAmount`.
- **`errors.As(err, &target)`** finds an error of a type in the chain and stores it in `target`:

  ```go
  var short *InsufficientFundsError
  if errors.As(err, &short) {
  	fmt.Println(short.Need - short.Have)
  }
  ```

- **Conventions:** error messages are lower case with no full stop, sentinel names start with `Err`, error types end with `Error`, and `error` is the last return value. On error, return the zero value for the other results (`Transaction{}`, `nil`, `0`).

#### Note: pointer or value receiver for an error type?

Pointer receivers are the common choice for struct error types. The standard library does it: `*fs.PathError`, `*net.OpError`, `*json.SyntaxError`, `*strconv.NumError`, `*url.Error`. Value receivers also appear, mostly for small value-like types such as `syscall.Errno` (an integer), and in application code for small immutable errors.

Why pointers are the default for structs:

- **Identity:** `errors.Is` compares with `==`. For pointers that means "the same error object". For struct values it means "all fields equal", so two separate failures with the same data would look identical.
- **Convention:** `errors.As` targets are expected to look like `*T`.
- **Consistency:** if a type has any pointer-receiver method, give them all pointer receivers. Error types often gain an `Unwrap` method later.
- **Safety:** with a pointer receiver, only `*InsufficientFundsError` implements `error`. Returning the plain struct is a compile error, so you cannot do it by mistake.
- **Cost:** a nil `*InsufficientFundsError` would panic inside `Error`. Never store a nil pointer of this type in an `error` variable (see lesson 4).

Two points to remember:

- **Return and match the same form.** `errors.As` matches the exact type. If you return `&InsufficientFundsError{...}`, the target must be `var ife *InsufficientFundsError`. A target of `var ife InsufficientFundsError` compiles but never matches, so `errors.As` quietly returns `false`.
- **`errors.Is` suits sentinels, `errors.As` suits types with data.** `errors.Is(err, &InsufficientFundsError{...})` compares addresses, so it is almost never true. Use `errors.As` to read `Need` and `Have`.

Default: a pointer receiver for struct error types. Use a value receiver only for a small, immutable error that you deliberately compare by value.

### 8. Maps

```go
m := make(map[string]PaymentMethod)   // or map[string]PaymentMethod{}
m["cash"] = Cash{}                     // insert or replace
v := m["cash"]                         // missing key gives the zero value (nil here)
v, ok := m["paypal"]                   // comma-ok: ok is false if missing
delete(m, "cash")
len(m)

totals := map[string]Amount{}
totals["cash"] += 399                  // works even if the key was missing (0 + 399)
```

- The zero value of a map is `nil`. Reading a nil map is fine, but **writing to it panics**, so a constructor like `NewProcessor` must `make` it.
- `for k, v := range m` visits keys in a **random order**. For stable output, collect the keys and sort them:

  ```go
  keys := make([]string, 0, len(m))
  for k := range m {
  	keys = append(keys, k)
  }
  sort.Strings(keys)
  ```

### 9. Slices

```go
parts := make([]Amount, n)          // n zero values, ready to index
parts[0] += 1
history = append(history, tx)        // appending to a nil slice is fine

cp := make([]Transaction, len(history))
copy(cp, history)                    // a copy callers cannot use to change history
```

- `for i, tx := range history` gives `tx` as a **copy** of each element. To change the element, assign through the index: `history[i].Refunded = true`.
- **Variadic** parameters collect arguments into a slice: `func TotalAvailable(ms ...PaymentMethod)` is called as `TotalAvailable(a, b)` or `TotalAvailable(list...)`, and `ms` has type `[]PaymentMethod`.

### 10. Formatting with fmt

| Verb | Prints | Example |
|---|---|---|
| `%v` | default format (uses `String()` if present) | `$12.34` |
| `%s` | string, or `String()` / `Error()` | `card *4242` |
| `%q` | quoted string | `"paypal"` |
| `%d` | integer | `1234` |
| `%02d` | integer padded to 2 digits with zeros | `05` |
| `%-20s` | left-aligned in 20 columns | `cash                ` |
| `%9s` | right-aligned in 9 columns | `   $3.99` |
| `%T` | the value's type | `*main.Card` |
| `%+v` | struct with field names | `{ID:1 Method:cash ...}` |

- `fmt.Sprintf` returns a string, `fmt.Printf` prints to the screen, `fmt.Fprintf(w, ...)` writes to any `io.Writer`.
- `"card *" + c.Last4` joins strings with `+`, which is fine for short ones.

## Expected output

When everything passes, `go run ./practice/02-payments` prints:

```text
register: payment method is nil
register: payment method already registered
methods: card *4242, cash, gift card WELCOME10

== Checkout ==
paid #1: $42.50 with card *4242
paid #2: $7.25 with gift card WELCOME10
declined: gift card WELCOME10 is $2.25 short
paid #3: $3.99 with cash
error: unknown payment method: "paypal"
declined: card *4242 is $22.50 short
error: charge cash: amount must be positive
paid #4: $15.00 with card *4242

== Refunds ==
refund #1: ok
refund #1: transaction already refunded
refund #2: payment method does not support refunds
refund #99: unknown transaction

== Methods ==
  card *4242: $85.00 of $100.00 left
  gift card WELCOME10: $2.75 left
  cash: no limit
available: $87.75

== Split the bill ==
$10.00 three ways: [$3.34 $3.33 $3.33]

== Report ==
#1 card *4242              $42.50 (refunded)
#2 gift card WELCOME10      $7.25
#3 cash                     $3.99
#4 card *4242              $15.00
totals:
  card *4242              $15.00
  cash                     $3.99
  gift card WELCOME10      $7.25
```

## Stretch goals

- Add a `Wallet` type with a `TopUp(Amount)` method that implements `RefundableMethod` and `Balancer`. Register it in `main.go`. Which code in `processor.go` and `report.go` did you have to change? (Only `Describe`, if you want a custom line.)
- Add `func (p *Processor) SplitCharge(amount Amount, names ...string) ([]Transaction, error)` that uses `Amount.Split`. If one part fails, refund the parts already charged where you can. What should happen to a gift card part that cannot be refunded?
- Make `Register` also reject a typed nil like `(*Card)(nil)`. Can you do it without `reflect`? (Hint: a type switch with `case *Card: if v == nil`.)
- Replace `sort.Strings` in `Methods` with `slices.Sorted(maps.Keys(p.methods))`. It needs Go 1.23: bump the `go` line in `go.mod`.
