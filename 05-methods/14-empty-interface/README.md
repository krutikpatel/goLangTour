# The empty interface

*Methods and interfaces · lesson 14*

The interface type that specifies zero methods is known as the *empty interface*:

```go
interface{}
```

An empty interface may hold values of any type.
(Every type implements at least zero methods.)

`any` is an alias for `interface{}`, and the two are completely
equivalent.

Empty interfaces are used by code that handles values of unknown type.
For example, `fmt.Print` takes any number of arguments of type `any`.

## Run it

```sh
go run ./05-methods/14-empty-interface
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/14
