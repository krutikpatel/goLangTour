# Methods continued

*Methods and interfaces · lesson 3*

You can declare a method on non-struct types, too.

In this example we see a numeric type `MyFloat` with an `Abs` method.

You can only declare a method with a receiver whose type is defined in the same
package as the method.
You cannot declare a method with a receiver whose type is defined in another
package (which includes the built-in types such as `int`).

## Run it

```sh
go run ./05-methods/03-methods-continued
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/methods/3
