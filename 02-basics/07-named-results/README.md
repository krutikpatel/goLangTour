# Named return values

*Packages, variables, and functions. · lesson 7*

Go's return values may be named. If so, they are treated as variables defined at the top of the function.

These names should be used to document the meaning of the return values.

A `return` statement without arguments returns the named return values. This is known as a "naked" return.

Naked return statements should be used only in short functions, as with the example shown here. They can harm readability in longer functions.

## Run it

```sh
go run ./02-basics/07-named-results
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/basics/7
