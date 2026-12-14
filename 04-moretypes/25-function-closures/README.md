# Function closures

*More types: structs, slices, and maps. · lesson 25*

Go functions may be closures. A closure is a function value that references variables from outside its body. The function may access and assign to the referenced variables; in this sense the function is "bound" to the variables.

For example, the `adder` function returns a closure. Each closure is bound to its own `sum` variable.

## Run it

```sh
go run ./04-moretypes/25-function-closures
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/25
