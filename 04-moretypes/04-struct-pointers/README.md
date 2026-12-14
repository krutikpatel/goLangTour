# Pointers to structs

*More types: structs, slices, and maps. · lesson 4*

Struct fields can be accessed through a struct pointer.

To access the field `X` of a struct when we have the struct pointer `p` we could
write `(*p).X`.
However, that notation is cumbersome, so the language permits us instead to
write just `p.X`, without the explicit dereference.

## Run it

```sh
go run ./04-moretypes/04-struct-pointers
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/4
