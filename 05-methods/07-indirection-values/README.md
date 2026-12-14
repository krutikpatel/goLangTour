# Methods and pointer indirection (2)

*Methods and interfaces · lesson 7*

The equivalent thing happens in the reverse direction.

Functions that take a value argument must take a value of that specific type:

```go
var v Vertex
fmt.Println(AbsFunc(v))  // OK
fmt.Println(AbsFunc(&v)) // Compile error!
```

while methods with value receivers take either a value or a pointer as the
receiver when they are called:

```go
var v Vertex
fmt.Println(v.Abs()) // OK
p := &v
fmt.Println(p.Abs()) // OK
```

In this case, the method call `p.Abs()` is interpreted as `(*p).Abs()`.

## Run it

```sh
go run ./05-methods/07-indirection-values
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/7
