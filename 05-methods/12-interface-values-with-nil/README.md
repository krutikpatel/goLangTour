# Interface values with nil underlying values

*Methods and interfaces · lesson 12*

If the concrete value inside the interface itself is nil,
the method will be called with a nil receiver.

In some languages this would trigger a null pointer exception,
but in Go it is common to write methods that gracefully handle being called
with a nil receiver (as with the method `M` in this example.)

Note that an interface value that holds a nil concrete value is itself non-nil.

## Run it

```sh
go run ./05-methods/12-interface-values-with-nil
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/12
