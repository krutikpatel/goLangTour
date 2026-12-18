package main

// TASK 2: the Circle struct, fmt.Stringer, and a pointer receiver.
//
// 1. A struct type Circle with one exported float64 field: Radius.
//
// 2. The three Shape methods, with VALUE receivers:
//
//	Area() float64       // pi * r * r    (use math.Pi from package "math")
//	Perimeter() float64  // 2 * pi * r
//	Name() string        // returns "circle"
//
// 3. A String method with a VALUE receiver, so Circle satisfies
//    fmt.Stringer and fmt.Println(c) prints it nicely:
//
//	String() string      // "circle(r=1.5)": the radius with 1 decimal place
//
//    Careful: do not pass c itself to fmt.Sprintf with %v inside String,
//    or String calls itself forever. Format c.Radius instead.
//
// 4. A method with a POINTER receiver that changes the circle in place:
//
//	Scale(factor float64)  // multiplies Radius by factor, returns nothing
//
//    Think about why this one must use *Circle while the others need not.
//
// There is no constructor for Circle: callers write Circle{Radius: 2}.
//
// Check it (from this folder):
//
//	go test -v shape.go circle.go circle_test.go
