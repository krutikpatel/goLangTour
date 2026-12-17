package main

import (
	"fmt"
	"math"
)

func main() {
	// The tour runs this line to show a compile error. It is commented out so the
	// repo builds. Uncomment it, run, read the error, then fix it.
	fmt.Println(math.Pi) // fixed: exported names start with a capital letter
	_ = math.Abs
	fmt.Println("Uncomment the math.pi line in main.go to see the error.")
}
