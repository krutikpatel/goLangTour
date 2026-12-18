package main

// TASKS 4 and 5: functions that work on any Shape.
//
// TASK 4: a type switch.
//
//	func Dimensions(s Shape) string
//
// Use a type switch (switch v := s.(type)) to return the size of the
// concrete shape inside s, with 1 decimal place:
//
//	Rect     ->  "4.0 x 2.0"   (Width x Height)
//	Square   ->  "side=3.0"    (its Width)
//	Circle   ->  "r=1.5"       (its Radius)
//	nil      ->  "none"        (s holds no shape at all)
//	anything else  ->  "?"     (for example a *Circle, which is not a Circle)
//
// TASK 5: loops over a slice of interfaces.
//
//	func TotalArea(shapes []Shape) float64
//
// Returns the sum of Area() over all shapes; 0 for an empty or nil slice.
//
//	func Largest(shapes []Shape) Shape
//
// Returns the shape with the biggest Area(). On a tie, keep the one that
// comes first. For an empty or nil slice, return nil.
//
// Check them (from this folder; main does not have to exist yet):
//
//	go test -v -run 'Task[45]' shape.go rect.go circle.go square.go helpers.go helpers_test.go
