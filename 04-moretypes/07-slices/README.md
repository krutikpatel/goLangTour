# Slices

*More types: structs, slices, and maps. · lesson 7*

An array has a fixed size.
A slice, on the other hand, is a dynamically-sized,
flexible view into the elements of an array.
In practice, slices are much more common than arrays.

The type `[]T` is a slice with elements of type `T`.

A slice is formed by specifying two indices, a low and
high bound, separated by a colon:

```go
a[low : high]
```

This selects a half-open range which includes the first
element, but excludes the last one.

The following expression creates a slice which includes
elements 1 through 3 of `a`:

```go
a[1:4]
```

## Run it

```sh
go run ./04-moretypes/07-slices
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/7
