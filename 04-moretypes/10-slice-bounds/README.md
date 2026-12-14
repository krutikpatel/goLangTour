# Slice defaults

*More types: structs, slices, and maps. · lesson 10*

When slicing, you may omit the high or low bounds to use their defaults instead.

The default is zero for the low bound and the length of the underlying slice or array for the high bound.

For the array

```go
var a [10]int
```

these slice expressions are equivalent:

```go
a[0:10]
a[:10]
a[0:]
a[:]
```

## Run it

```sh
go run ./04-moretypes/10-slice-bounds
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/10
