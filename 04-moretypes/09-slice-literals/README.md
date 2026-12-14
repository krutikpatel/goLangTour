# Slice literals

*More types: structs, slices, and maps. · lesson 9*

A slice literal is like an array literal without the length.

This is an array literal:

```go
[3]bool{true, true, false}
```

And this creates the same array as above,
then builds a slice that references it:

```go
[]bool{true, true, false}
```

## Run it

```sh
go run ./04-moretypes/09-slice-literals
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/9
