# Stacking defers

*Flow control statements: for, if, else, switch and defer · lesson 13*

Deferred function calls are pushed onto a stack. When a function returns, its
deferred calls are executed in last-in-first-out order.

To learn more about defer statements read this
[blog post](https://go.dev/blog/defer-panic-and-recover).

## Run it

```sh
go run ./03-flowcontrol/13-defer-multi
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/flowcontrol/13
