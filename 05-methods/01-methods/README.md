# Methods

*Methods and interfaces · lesson 1*

Go does not have classes.
However, you can define methods on types.

A method is a function with a special *receiver* argument.

The receiver appears in its own argument list between the `func` keyword and
the method name.

In this example, the `Abs` method has a receiver of type `Vertex` named `v`.

## Run it

```sh
go run ./05-methods/01-methods
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/1
