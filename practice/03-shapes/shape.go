package main

// TASK 1 (part 1 of 2): the Shape interface.
//
// Write an exported interface type named Shape with exactly these three
// methods:
//
//	Area() float64       // the area of the shape
//	Perimeter() float64  // the length around the outside
//	Name() string        // a short lower-case name: "rect", "circle", ...
//
// That is all this file needs: no structs, no functions. Every other file
// in this exercise uses Shape, so write it first.
//
// Remember: in Go a type implements an interface just by having its
// methods. You never write "implements Shape" anywhere.
