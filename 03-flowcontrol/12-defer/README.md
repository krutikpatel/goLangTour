# Defer

*Flow control statements: for, if, else, switch and defer · lesson 12*

A defer statement defers the execution of a function until the surrounding
function returns.

The deferred call's arguments are evaluated immediately, but the function call
is not executed until the surrounding function returns.

## Run it

```sh
go run ./03-flowcontrol/12-defer
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/flowcontrol/12
