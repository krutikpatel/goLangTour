# Exercise: Images

*Methods and interfaces · lesson 25*

Remember the [picture generator](https://go.dev/tour/moretypes/18) you wrote earlier? Let's write another one, but this time it will return an implementation of `image.Image` instead of a slice of data.

Define your own `Image` type, implement [the necessary methods](https://go.dev/pkg/image/#Image), and call `pic.ShowImage`.

`Bounds` should return a `image.Rectangle`, like `image.Rect(0, 0, w, h)`.

`ColorModel` should return `color.RGBAModel`.

`At` should return a color; the value `v` in the last picture generator corresponds to `color.RGBA{v, v, 255, 255}` in this one.

> **Note for this repo:** the original tour code for this page does not compile on purpose. To keep `go build ./...` green, `main.go` has a small stub or a commented-out line marked with a comment. Follow that comment to see the lesson as intended.

## Run it

```sh
go run ./05-methods/25-exercise-images
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/25
