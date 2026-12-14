# Exercise: rot13Reader

*Methods and interfaces · lesson 23*

A common pattern is an [io.Reader](https://go.dev/pkg/io/#Reader) that wraps another `io.Reader`, modifying the stream in some way.

For example, the [gzip.NewReader](https://go.dev/pkg/compress/gzip/#NewReader) function takes an `io.Reader` (a stream of compressed data) and returns a `*gzip.Reader` that also implements `io.Reader` (a stream of the decompressed data).

Implement a `rot13Reader` that implements `io.Reader` and reads from an `io.Reader`, modifying the stream by applying the [rot13](https://en.wikipedia.org/wiki/ROT13) substitution cipher to all alphabetical characters.

The `rot13Reader` type is provided for you.
Make it an `io.Reader` by implementing its `Read` method.

> **Note for this repo:** the original tour code for this page does not compile on purpose. To keep `go build ./...` green, `main.go` has a small stub or a commented-out line marked with a comment. Follow that comment to see the lesson as intended.

## Run it

```sh
go run ./05-methods/23-exercise-rot-reader
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/23
