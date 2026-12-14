# Stringers

*Methods and interfaces · lesson 17*

One of the most ubiquitous interfaces is [`Stringer`](https://go.dev/pkg/fmt/#Stringer) defined by the [`fmt`](https://go.dev/pkg/fmt/) package.

```go
type Stringer interface {
	String() string
}
```

A `Stringer` is a type that can describe itself as a string. The `fmt` package
(and many others) look for this interface to print values.

## Run it

```sh
go run ./05-methods/17-stringer
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/17
