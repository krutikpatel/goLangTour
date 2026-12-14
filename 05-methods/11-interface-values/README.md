# Interface values

*Methods and interfaces · lesson 11*

Under the hood, interface values can be thought of as a tuple of a value and a
concrete type:

```go
(value, type)
```

An interface value holds a value of a specific underlying concrete type.

Calling a method on an interface value executes the method of the same name on
its underlying type.

## Run it

```sh
go run ./05-methods/11-interface-values
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/11
