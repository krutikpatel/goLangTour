# Exported names

*Packages, variables, and functions. · lesson 3*

In Go, a name is exported if it begins with a capital letter.
For example, `Pizza` is an exported name, as is `Pi`, which is exported from
the `math` package.

`pizza` and `pi` do not start with a capital letter, so they are not exported.

When importing a package, you can refer only to its exported names.
Any "unexported" names are not accessible from outside the package.

Run the code. Notice the error message.

To fix the error, rename `math.pi` to `math.Pi` and try it again.

> **Note for this repo:** the original tour code for this page does not compile on purpose. To keep `go build ./...` green, `main.go` has a small stub or a commented-out line marked with a comment. Follow that comment to see the lesson as intended.

## Run it

```sh
go run ./02-basics/03-exported-names
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/basics/3
