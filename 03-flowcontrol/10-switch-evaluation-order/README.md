# Switch evaluation order

*Flow control statements: for, if, else, switch and defer · lesson 10*

Switch cases evaluate cases from top to bottom, stopping when a case succeeds.

(For example,

```go
switch i {
case 0:
case f():
}
```

does not call `f` if `i==0`.)

## Run it

```sh
go run ./03-flowcontrol/10-switch-evaluation-order
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/flowcontrol/10
