# Exercise: Slices

*More types: structs, slices, and maps. · lesson 18*

Implement `Pic`. It should return a slice of length `dy`, each element of which is a slice of `dx` 8-bit unsigned integers. When you run the program, it will display your picture, interpreting the integers as grayscale (well, bluescale) values.

The choice of image is up to you. Interesting functions include `(x+y)/2`, `x*y`, and `x^y`.

(You need to use a loop to allocate each `[]uint8` inside the `[][]uint8`.)

(Use `uint8(intValue)` to convert between types.)

> **Note for this repo:** the original tour code for this page does not compile on purpose. To keep `go build ./...` green, `main.go` has a small stub or a commented-out line marked with a comment. Follow that comment to see the lesson as intended.

## Run it

```sh
go run ./04-moretypes/18-exercise-slices
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/18
