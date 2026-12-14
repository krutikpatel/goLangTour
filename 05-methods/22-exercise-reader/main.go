package main

import "golang.org/x/tour/reader"

type MyReader struct{}

// TODO: Add a Read([]byte) (int, error) method to MyReader.

func main() {
	// TODO: once MyReader has a Read method, uncomment the next line.
	// reader.Validate(MyReader{})
	_ = reader.Validate
}
