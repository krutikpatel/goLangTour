# Arrays

*More types: structs, slices, and maps. · lesson 6*

The type `[n]T` is an array of `n` values of type `T`.

The expression

```go
var a [10]int
```

declares a variable `a` as an array of ten integers.

An array's length is part of its type, so arrays cannot be resized.
This seems limiting, but don't worry;
Go provides a convenient way of working with arrays.

## Run it

```sh
go run ./04-moretypes/06-array
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/6
