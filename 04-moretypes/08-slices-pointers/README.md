# Slices are like references to arrays

*More types: structs, slices, and maps. · lesson 8*

A slice does not store any data,
it just describes a section of an underlying array.

Changing the elements of a slice modifies the
corresponding elements of its underlying array.

Other slices that share the same underlying array will see those changes.

## Run it

```sh
go run ./04-moretypes/08-slices-pointers
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/8
