# Interfaces

*Methods and interfaces · lesson 9*

An *interface type* is defined as a set of method signatures.

A value of interface type can hold any value that implements those methods.

**Note:** There is an error in the example code on line 22.
`Vertex` (the value type) doesn't implement `Abser` because
the `Abs` method is defined only on `*Vertex` (the pointer type).

> **Note for this repo:** the original tour code for this page does not compile on purpose. To keep `go build ./...` green, `main.go` has a small stub or a commented-out line marked with a comment. Follow that comment to see the lesson as intended.

## Run it

```sh
go run ./05-methods/09-interfaces
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/9
