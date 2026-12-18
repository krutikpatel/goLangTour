# Practice 3: Shapes (write it yourself)

*Structs, methods and interfaces. About 45 minutes.*

This one is different from practices 1 and 2: there is **no starter code**. Every `.go` file holds only `package main` and a comment that says exactly what to write in it: the types, the method signatures and how they behave. You write every line.

You will build a few shapes behind one `Shape` interface, a `Square` that reuses `Rect` by embedding, and a small program that prints them.

| File | What you write | Topics |
|---|---|---|
| `shape.go` | The `Shape` interface | defining an interface |
| `rect.go` | `Rect`, `NewRect`, and its three methods | structs, constructors returning errors, value receivers |
| `circle.go` | `Circle`, its methods, `String` and `Scale` | `fmt.Stringer`, pointer receivers |
| `square.go` | `Square`, which embeds `Rect`, and `NewSquare` | struct embedding, promoted methods, overriding |
| `helpers.go` | `Dimensions`, `TotalArea`, `Largest` | type switches, slices of interfaces, nil interfaces |
| `main.go` | `func main` | putting it together, `fmt.Printf` widths |
| `*_test.go` | One test per task. **Already written, don't change them.** | |

All files are in `package main`, so they use each other's types with no imports.

## Learning objectives

By the end you will be able to do each of the things below. Each one has a short explanation and an example to revise from. The examples use other types (animals, lamps, counters), so they show the idea without writing the exercise for you.

### 1. Structs and constructors

Declare a struct with exported fields, and write a `NewX` function that checks its inputs and returns `(X, error)`.

Go has no constructors built in. By convention a function named `NewX` builds an `X`, and returns an error when the inputs make no sense. On error, return the zero value of the struct.

```go
type Lamp struct {
	Watts int
	Color string
}

func NewLamp(watts int, color string) (Lamp, error) {
	if watts <= 0 {
		return Lamp{}, fmt.Errorf("invalid watts %d", watts)
	}
	return Lamp{Watts: watts, Color: color}, nil
}

l, err := NewLamp(60, "warm")
if err != nil {
	fmt.Println("error:", err)
	return
}
fmt.Println(l.Watts) // 60
```

Remember: callers check `err != nil` first, and only use the value when `err` is nil.

### 2. Methods with value and pointer receivers

Add methods to a struct, and pick a pointer receiver when the method changes the struct.

A value receiver gets a copy of the struct, so it can read but its changes are lost. A pointer receiver gets the address, so it changes the caller's value. Go takes the address for you when you call a pointer method on a variable.

```go
type Counter struct{ N int }

func (c Counter) Show() string { return fmt.Sprintf("count=%d", c.N) } // reads only
func (c *Counter) Add(k int)   { c.N += k }                          // changes c

c := Counter{}
c.Add(5)              // Go writes (&c).Add(5)
fmt.Println(c.Show()) // count=5
```

Remember: value-receiver methods belong to both `T` and `*T`; pointer-receiver methods belong only to `*T`.

### 3. Interfaces

Define an interface, satisfy it with several struct types without writing `implements`, and call methods through it.

An interface is a list of method signatures. Any type with all those methods implements it. A variable or slice of the interface type can hold any of them, and each call runs the right type's method.

```go
type Animal interface {
	Sound() string
	Legs() int
}

type Dog struct{}
type Bird struct{}

func (Dog) Sound() string  { return "woof" }
func (Dog) Legs() int      { return 4 }
func (Bird) Sound() string { return "tweet" }
func (Bird) Legs() int     { return 2 }

zoo := []Animal{Dog{}, Bird{}}
for _, a := range zoo {
	fmt.Println(a.Sound(), a.Legs()) // woof 4, then tweet 2
}
```

Remember: if one method is missing, the compiler tells you when you try to use the type as the interface.

### 4. fmt.Stringer

Give a type a `String() string` method so that `fmt.Println` prints it your way.

`fmt.Stringer` is a one-method interface from the standard library. `fmt` checks every value it prints, and calls `String()` if the value has it.

```go
type Point struct{ X, Y int }

func (p Point) String() string { return fmt.Sprintf("(%d, %d)", p.X, p.Y) }

fmt.Println(Point{1, 2})          // (1, 2)
fmt.Println("at", Point{3, 4})    // at (3, 4)
```

Remember: inside `String`, format the fields, never `p` itself with `%v`, or `String` calls itself forever.

### 5. Struct embedding

Reuse one struct inside another by embedding it, and override one of its methods.

Write a type name inside a struct with no field name. Its fields and methods are *promoted*: you can use them on the outer struct directly. If the outer struct declares a method with the same name, that one wins. The inner one is still there, through the field named after its type.

```go
type Engine struct{ HP int }

func (e Engine) Start() string { return "vroom" }
func (e Engine) Kind() string  { return "engine" }

type Car struct {
	Engine // embedded: the field is named Engine
	Seats  int
}

func (c Car) Kind() string { return "car" } // overrides Engine.Kind

c := Car{Engine: Engine{HP: 150}, Seats: 4}
c.HP            // 150, promoted field
c.Start()       // "vroom", promoted method
c.Kind()        // "car"
c.Engine.Kind() // "engine", still reachable
```

Remember: embedding is not inheritance. A `Car` is not an `Engine`: you cannot pass a `Car` where an `Engine` is expected. It just gets `Engine`'s methods, which can make it satisfy the same interfaces.

### 6. Type switches and nil interfaces

Find out which concrete type an interface value holds, read that type's fields, and handle an interface that holds nothing.

Inside each `case`, the variable has that case's type, so you can read its fields. An interface variable that was never given a value is `nil`, and `case nil` catches it.

```go
func describe(a Animal) string {
	switch v := a.(type) {
	case Dog:
		return "a dog" // v is a Dog here
	case Bird:
		return "a bird"
	case nil:
		return "nothing"
	default:
		return fmt.Sprintf("something else: %T", v)
	}
}

var a Animal
describe(a)       // "nothing"
describe(Bird{})  // "a bird"
describe(&Bird{}) // "something else: *main.Bird": *Bird is a different type
```

Remember: types must match exactly. `*Bird` does not match `case Bird`, and a `Car` does not match `case Engine`.

## How to work

Do the tasks in order. Each task only uses files from the tasks before it, so you never need to look ahead.

`go test` compiles every file in a folder, and the test files mention types you have not written yet. So until the end, test each task by naming its files. Run these **from this folder** (`cd practice/03-shapes`):

| Task | Command |
|---|---|
| 1 | `go test -v shape.go rect.go rect_test.go` |
| 2 | `go test -v shape.go circle.go circle_test.go` |
| 3 | `go test -v shape.go rect.go square.go square_test.go` |
| 4 and 5 | `go test -v -run 'Task[45]' shape.go rect.go circle.go square.go helpers.go helpers_test.go` |

Once you've written `main`, run everything the normal way from the repo root:

```sh
go run ./practice/03-shapes      # prints the output at the bottom of this page
go test ./practice/03-shapes     # every task's test, including main's output
```

You are done when `go test ./practice/03-shapes` prints `ok`. There are no solutions in this repo, on purpose. If you get stuck on syntax, the [Lessons](#lessons) section has everything you need.

**About CI:** an empty `main` package can't build, so the CI workflow (`.github/workflows/build.yml`) leaves this folder out of `go build` and `go vet` (see `WIY` there). Your editor will show errors in the test files until you've written the types. That's expected.

## Task sequence

| # | File | Goal | Concepts to apply | Builds on |
|---|---|---|---|---|
| 1 | `shape.go`, `rect.go` | `Shape` interface; `Rect` with `NewRect`, `Area`, `Perimeter`, `Name` | interface declaration, struct, constructor returning `(T, error)`, `fmt.Errorf`, value receivers | none |
| 2 | `circle.go` | `Circle` with the Shape methods, `String` and `Scale` | `math.Pi`, `fmt.Stringer`, pointer receiver, implicit implementation | 1 (`Shape`) |
| 3 | `square.go` | `Square` embeds `Rect`; `NewSquare`; own `Name` | struct embedding, promoted fields and methods, overriding, passing an error on | 1 |
| 4 | `helpers.go` | `Dimensions` describes any shape's size | type switch, `case nil`, `default`, `fmt.Sprintf("%.1f")` | 1, 2, 3 |
| 5 | `helpers.go` | `TotalArea` and `Largest` | `range` over `[]Shape`, calling through an interface, returning a nil interface | 1, 2, 3 |
| 6 | `main.go` | `main` prints the shapes, the largest and the total | composite literals, ignoring a value with `_`, `fmt.Printf` width verbs | 1 to 5 |

## Tasks

The comment at the top of each file has the exact signatures and rules. In short:

1. **`Shape` and `Rect`.** `Shape` has `Area() float64`, `Perimeter() float64` and `Name() string`. `Rect` has `Width` and `Height`, and `NewRect(width, height float64) (Rect, error)` refuses sizes of 0 or less with the error `invalid rect size 0 x 5`. Write the three methods with value receivers, and `Rect` is a `Shape`.
2. **`Circle`.** One field, `Radius`, and the three Shape methods. `String()` returns `circle(r=1.5)`. `Scale(factor float64)` multiplies the radius, so it needs a pointer receiver. Ask yourself: what would happen to `c.Radius` if `Scale` had a value receiver?
3. **`Square`.** Embed `Rect`, build it in `NewSquare(side float64) (Square, error)` with `NewRect(side, side)`, and add only `Name()`. Area and perimeter come from `Rect` for free.
4. **`Dimensions`.** A type switch returns `4.0 x 2.0`, `side=3.0`, `r=1.5`, `none` for nil, and `?` for anything else. Note that `&Circle{...}` gives `?`, because `*Circle` and `Circle` are different types.
5. **`TotalArea` and `Largest`.** Loop over a `[]Shape`. `Largest` keeps the first shape on a tie and returns `nil` for an empty slice.
6. **`main`.** Follow the six steps in `main.go`. The test captures what `main` prints and compares it line by line with the output below.

## Lessons

Everything you need for this exercise, in one place.

### Struct types and literals

```go
type Rect struct {
	Width, Height float64 // two fields of the same type on one line
}

r := Rect{Width: 4, Height: 2} // keyed literal: clearest, order doesn't matter
r2 := Rect{}                   // zero value: Width 0, Height 0
r.Width                        // read a field
r == r2                        // structs of comparable fields can use ==
```

- A capitalised name (`Width`, `Rect`, `NewRect`) is **exported**. In one `package main` everything is visible anyway, but exported is the convention for types other code would use.
- `fmt.Printf("%+v", r)` prints `{Width:4 Height:2}`, which is handy when debugging.

### Constructors and errors

```go
func NewThing(n float64) (Thing, error) {
	if n <= 0 {
		return Thing{}, fmt.Errorf("invalid thing %g", n)
	}
	return Thing{N: n}, nil
}
```

- `fmt.Errorf` builds an `error` with a message, using the same verbs as `Printf`. `%g` prints a float in its shortest form: `0`, `5`, `1.5`.
- The `||` operator means "or": `if a <= 0 || b <= 0`.
- To pass an error on unchanged: `if err != nil { return Thing{}, err }`.

### Methods and receivers

```go
func (r Rect) Area() float64 { return r.Width * r.Height } // value receiver
func (c *Circle) Scale(f float64) { c.Radius *= f }          // pointer receiver
```

- The receiver goes in brackets before the method name. Call the method with a dot: `r.Area()`.
- A **value receiver** works on a copy: use it for methods that only read.
- A **pointer receiver** works on the original: use it when the method changes a field. With `c := Circle{}`, `c.Scale(2)` works because Go turns it into `(&c).Scale(2)`.
- `*=` multiplies in place: `x *= 2` is `x = x * 2`.
- **Convention:** Go style usually keeps all of a type's receivers the same kind. `Circle` mixes them on purpose here, so you can see the difference. Its value-receiver methods still make both `Circle` and `*Circle` a `Shape`.

### Interfaces

```go
type Shape interface {
	Area() float64
	Perimeter() float64
	Name() string
}

var s Shape = Rect{Width: 4, Height: 2} // ok if Rect has all three methods
s.Area()                                 // runs Rect's Area
shapes := []Shape{Rect{...}, Circle{...}}
```

- A type implements an interface by having every method with the same name, parameters and results. There is no keyword.
- An interface value remembers which concrete type it holds, so `s.Name()` calls the right one.
- A nil interface (`var s Shape`) holds nothing. Calling a method on it panics. Comparing it with `nil` is fine: `if best == nil`.
- `fmt.Stringer` is just `interface { String() string }`. Any type with that method prints with it.

### Embedding

```go
type Square struct {
	Rect // embedded: no field name, the field is called Rect
}

sq := Square{Rect: Rect{Width: 3, Height: 3}}
sq.Width     // promoted field, same as sq.Rect.Width
sq.Area()    // promoted method, same as sq.Rect.Area()
```

- Declare a method with the same name on the outer type to override: `func (s Square) Name() string`. Then `sq.Name()` uses Square's, and `sq.Rect.Name()` still uses Rect's.
- Promoted methods count for interfaces: a `Square` with `Area`, `Perimeter` (from `Rect`) and `Name` (its own) is a `Shape`.

### Type switches

```go
switch v := s.(type) {
case Rect:
	// v is a Rect: v.Width works
case Circle:
	// v is a Circle: v.Radius works
case nil:
	// s holds nothing
default:
	// none matched; v has the same type as s
}
```

- Cases match the exact type: `Square` does not match `case Rect`, even though it embeds one, and `*Circle` does not match `case Circle`.

### Loops over slices

```go
total := 0.0
for _, s := range shapes { // _ drops the index
	total += s.Area()
}
```

- A `range` over a nil or empty slice runs zero times, so no special case is needed for the total.
- To find a maximum, keep the best so far in a variable that starts as `nil`, and replace it only when a shape is strictly bigger (`>`, not `>=`), which keeps the first one on a tie.

### Printf widths

| Verb | Means | Example |
|---|---|---|
| `%.1f` | float, 1 decimal place | `4.0` |
| `%6.2f` | float, 2 decimals, at least 6 wide, padded on the left | `  8.00` |
| `%-8s` | string, at least 8 wide, padded on the right | `rect    ` |
| `%g` | float, shortest form | `5`, `1.5` |

## Expected output

`go run ./practice/03-shapes` must print exactly:

```
error: invalid rect size 0 x 5
scaled: circle(r=2.0)
rect     4.0 x 2.0  area   8.00   perimeter  12.00
circle   r=1.5      area   7.07   perimeter   9.42
square   side=3.0   area   9.00   perimeter  12.00
circle   r=2.0      area  12.57   perimeter  12.57
largest: circle r=2.0
total area: 36.63
```
