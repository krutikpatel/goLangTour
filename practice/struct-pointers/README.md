# Practice: struct pointers

These exercises follow the Tour lesson [04-moretypes/04-struct-pointers](../../04-moretypes/04-struct-pointers).
Each folder holds a `main.go` with `// TODO` stubs and a `main_test.go` that checks them.

| # | Exercise | What it practises |
|---|----------|-------------------|
| 01 | [modify-through-pointer](01-modify-through-pointer) | value vs pointer parameters, aliasing |
| 02 | [constructor](02-constructor) | `NewX() *X`, mutating through pointers |
| 03 | [nil-pointers](03-nil-pointers) | nil checks, pointer fields, walking a chain |
| 04 | [range-gotcha](04-range-gotcha) | range copies, `&slice[i]`, `[]*T`, `map[K]*T` |
| 05 | [linked-list](05-linked-list) | building and relinking pointer structures |

## Workflow

```sh
go run  ./practice/struct-pointers/01-modify-through-pointer   # see what it prints
go test ./practice/struct-pointers/01-modify-through-pointer   # check your work
go test ./practice/struct-pointers/...                         # check everything
```

All tests fail until you fill in the stubs. That's expected.

Reference answers are in [solutions/](solutions). Try each exercise yourself first.
