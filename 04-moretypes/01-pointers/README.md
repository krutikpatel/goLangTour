# Pointers

*More types: structs, slices, and maps. · lesson 1*

Go has pointers.
A pointer holds the memory address of a value.

The type `*T` is a pointer to a `T` value. Its zero value is `nil`.

```go
var p *int
```

The `&` operator generates a pointer to its operand.

```go
i := 42
p = &i
```

The `*` operator denotes the pointer's underlying value.

```go
fmt.Println(*p) // read i through the pointer p
*p = 21         // set i through the pointer p
```

This is known as "dereferencing" or "indirecting".

Unlike C, Go has no pointer arithmetic.

## Run it

```sh
go run ./04-moretypes/01-pointers
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/1
