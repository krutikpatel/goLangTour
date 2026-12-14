# Choosing a value or pointer receiver

*Methods and interfaces · lesson 8*

There are two reasons to use a pointer receiver.

The first is so that the method can modify the value that its receiver points to.

The second is to avoid copying the value on each method call.
This can be more efficient if the receiver is a large struct, for example.

In this example, both `Scale` and `Abs` are methods with receiver type `*Vertex`,
even though the `Abs` method needn't modify its receiver.

In general, all methods on a given type should have either value or pointer
receivers, but not a mixture of both.
(We'll see why over the next few pages.)

## Run it

```sh
go run ./05-methods/08-methods-with-pointer-receivers
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/8
