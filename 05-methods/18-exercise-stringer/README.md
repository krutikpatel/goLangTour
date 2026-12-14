# Exercise: Stringers

*Methods and interfaces · lesson 18*

Make the `IPAddr` type implement `fmt.Stringer` to print the address as
a dotted quad.

For instance, `IPAddr{1, 2, 3, 4}` should print as `"1.2.3.4"`.

## Run it

```sh
go run ./05-methods/18-exercise-stringer
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/18
