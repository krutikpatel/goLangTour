# Default Selection

*Concurrency · lesson 6*

The `default` case in a `select` is run if no other case is ready.

Use a `default` case to try a send or receive without blocking:

```go
select {
case i := <-c:
	// use i
default:
	// receiving from c would block
}
```

## Run it

```sh
go run ./07-concurrency/06-default-selection
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/concurrency/6
