# Range continued

*More types: structs, slices, and maps. · lesson 17*

You can skip the index or value by assigning to `_`.

    for i, _ := range pow
    for _, value := range pow

If you only want the index, you can omit the second variable.

    for i := range pow

## Run it

```sh
go run ./04-moretypes/17-range-continued
```

Edit [`main.go`](main.go) and run it again. Original page: https://go.dev/tour/moretypes/17
