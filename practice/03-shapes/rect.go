package main

// TASK 1 (part 2 of 2): the Rect struct and its methods.
//
// 1. A struct type Rect with two exported float64 fields:
//
//	Width
//	Height
//
// 2. A constructor:
//
//	func NewRect(width, height float64) (Rect, error)
//
//    - If width or height is 0 or less, return the zero value Rect{} and
//      an error whose message is exactly
//          invalid rect size <width> x <height>
//      for example "invalid rect size 0 x 5". Use fmt.Errorf with the %g
//      verb for both numbers.
//    - Otherwise return the Rect and a nil error.
//
// 3. Three methods with VALUE receivers (they only read the Rect), which
//    make Rect satisfy the Shape interface from shape.go:
//
//	Area() float64       // Width * Height
//	Perimeter() float64  // 2 * (Width + Height)
//	Name() string        // returns "rect"
//
// Check it (from this folder):
//
//	go test -v shape.go rect.go rect_test.go
