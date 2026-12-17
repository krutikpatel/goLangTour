// Exercise 01: modifying a struct through a pointer.
//
// Go passes everything by value. A function that receives a Point gets a COPY;
// a function that receives a *Point can change the caller's Point.
//
// TODO:
//  1. Implement MoveCopy so it returns a NEW point shifted by (dx, dy)
//     without touching the original.
//  2. Implement Move so it shifts the caller's point in place.
//  3. Implement Swap so it exchanges the X and Y fields of the point in place.
//  4. Before running, predict what main prints. Then run it.
//
// Check:  go test ./practice/struct-pointers/01-modify-through-pointer
package main

import "fmt"

type Point struct {
	X, Y int
}

// MoveCopy returns p shifted by (dx, dy). The caller's point must not change.
func MoveCopy(p Point, dx, dy int) Point {
	p.X += dx
	p.Y += dy
	return p
}

// Move shifts *p by (dx, dy) in place.
func Move(p *Point, dx, dy int) {
	p.X += dx
	p.Y += dy
}

// Swap exchanges p.X and p.Y in place.
func Swap(p *Point) {
	var temp = p.X
	p.X = p.Y
	p.Y = temp
}

func main() {
	a := Point{1, 2}
	b := MoveCopy(a, 10, 10)
	fmt.Println("a:", a, "b:", b) // prediction?

	Move(&a, 5, 5)
	fmt.Println("a after Move:", a) // prediction?

	p := &a
	q := p
	q.X = 100
	fmt.Println("a:", a, "*p:", *p) // prediction? (p and q point to the same Point)

	Swap(&a)
	fmt.Println("a after Swap:", a)
}
