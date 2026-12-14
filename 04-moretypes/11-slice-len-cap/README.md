# Slice length and capacity

*More types: structs, slices, and maps. · lesson 11*

A slice has both a *length* and a *capacity*.

The length of a slice is the number of elements it contains.

The capacity of a slice is the number of elements in the underlying array,
counting from the first element in the slice.

The length and capacity of a slice `s` can be obtained using the expressions
`len(s)` and `cap(s)`.

You can extend a slice's length by re-slicing it,
provided it has sufficient capacity.
Try changing one of the slice operations in the example program to extend it
beyond its capacity and see what happens.

## Run it

```sh
go run ./04-moretypes/11-slice-len-cap
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/11
