# Packages

*Packages, variables, and functions. · lesson 1*

Every Go program is made up of packages.

Programs start running in package `main`.

This program is using the packages with import paths `"fmt"` and `"math/rand"`.

By convention, the package name is the same as the last element of the import path. For instance, the `"math/rand"` package comprises files that begin with the statement `package rand`.

## Run it

```sh
go run ./02-basics/01-packages
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/basics/1
