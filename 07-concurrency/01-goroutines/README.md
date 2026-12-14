# Goroutines

*Concurrency · lesson 1*

A *goroutine* is a lightweight thread managed by the Go runtime.

```go
go f(x, y, z)
```

starts a new goroutine running

```go
f(x, y, z)
```

The evaluation of `f`, `x`, `y`, and `z` happens in the current goroutine and the execution of `f` happens in the new goroutine.

Goroutines run in the same address space, so access to shared memory must be synchronized. The [`sync`](https://go.dev/pkg/sync/) package provides useful primitives, although you won't need them much in Go as there are other primitives. (See the next slide.)

## Run it

```sh
go run ./07-concurrency/01-goroutines
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/concurrency/1
