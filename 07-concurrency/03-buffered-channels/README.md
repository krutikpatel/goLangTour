# Buffered Channels

*Concurrency · lesson 3*

Channels can be *buffered*.  Provide the buffer length as the second argument to `make` to initialize a buffered channel:

```go
ch := make(chan int, 100)
```

Sends to a buffered channel block only when the buffer is full. Receives block when the buffer is empty.

Modify the example to overfill the buffer and see what happens.

## Run it

```sh
go run ./07-concurrency/03-buffered-channels
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/concurrency/3
