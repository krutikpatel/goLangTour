# Interfaces are implemented implicitly

*Methods and interfaces · lesson 10*

A type implements an interface by implementing its methods.
There is no explicit declaration of intent, no "implements" keyword.

Implicit interfaces decouple the definition of an interface from its
implementation, which could then appear in any package without prearrangement.

## Run it

```sh
go run ./05-methods/10-interfaces-are-satisfied-implicitly
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/10
