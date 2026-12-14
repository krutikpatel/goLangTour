# Select

*Concurrency · lesson 5*

The `select` statement lets a goroutine wait on multiple communication operations.

A `select` blocks until one of its cases can run, then it executes that case.  It chooses one at random if multiple are ready.

## Run it

```sh
go run ./07-concurrency/05-select
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/concurrency/5
