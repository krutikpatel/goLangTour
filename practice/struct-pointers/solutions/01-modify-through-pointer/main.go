package main

import "fmt"

type Point struct{ X, Y int }

func MoveCopy(p Point, dx, dy int) Point {
	p.X += dx // p is already a copy, so changing it is safe
	p.Y += dy
	return p
}

func Move(p *Point, dx, dy int) {
	p.X += dx // shorthand for (*p).X += dx
	p.Y += dy
}

func Swap(p *Point) {
	p.X, p.Y = p.Y, p.X
}

func main() {
	a := Point{1, 2}
	b := MoveCopy(a, 10, 10)
	fmt.Println("a:", a, "b:", b) // a: {1 2} b: {11 12}

	Move(&a, 5, 5)
	fmt.Println("a after Move:", a) // {6 7}

	p := &a
	q := p
	q.X = 100
	fmt.Println("a:", a, "*p:", *p) // a: {100 7} *p: {100 7}

	Swap(&a)
	fmt.Println("a after Swap:", a) // {7 100}
}
