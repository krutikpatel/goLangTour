package main

// TASK 3: Square, built by embedding Rect.
//
// 1. A struct type Square that EMBEDS Rect: list the type Rect inside the
//    struct with no field name. Do not add any other fields.
//
//    Embedding promotes Rect's fields and methods, so a Square gets
//    Width, Height, Area() and Perimeter() without writing them again.
//
// 2. A constructor that reuses NewRect from rect.go:
//
//	func NewSquare(side float64) (Square, error)
//
//    - Call NewRect(side, side). If it returns an error, return the zero
//      value Square{} and that same error, unchanged.
//    - Otherwise return a Square that holds the Rect, and a nil error.
//
// 3. One method, with a VALUE receiver, that overrides the promoted one:
//
//	Name() string        // returns "square"
//
//    Do not change Rect's Name: sq.Rect.Name() must still return "rect".
//
// Do not write Area or Perimeter for Square. Rect's versions already give
// the right answer, and Square is a Shape without them.
//
// Check it (from this folder):
//
//	go test -v shape.go rect.go square.go square_test.go
