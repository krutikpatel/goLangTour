# Nil interface values

*Methods and interfaces · lesson 13*

A nil interface value holds neither value nor concrete type.

Calling a method on a nil interface is a run-time error because there is no
type inside the interface tuple to indicate which *concrete* method to call.

## Run it

```sh
go run ./05-methods/13-nil-interface-values
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/13
