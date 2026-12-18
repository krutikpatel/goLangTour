package main

import (
	"fmt"
	"math"
	"testing"
)

// Task 2 test. Run it from this folder:
//
//	go test -v shape.go circle.go circle_test.go

func TestTask2Circle(t *testing.T) {
	c := Circle{Radius: 1.5}

	var s Shape = c // a Circle value is a Shape
	if got, want := s.Area(), math.Pi*1.5*1.5; math.Abs(got-want) > 1e-9 {
		t.Errorf("Area() = %.4f, want %.4f", got, want)
	}
	if got, want := s.Perimeter(), 2*math.Pi*1.5; math.Abs(got-want) > 1e-9 {
		t.Errorf("Perimeter() = %.4f, want %.4f", got, want)
	}
	if got := s.Name(); got != "circle" {
		t.Errorf("Name() = %q, want %q", got, "circle")
	}

	// String makes Circle a fmt.Stringer, so fmt prints it with String.
	var str fmt.Stringer = c
	if got := str.String(); got != "circle(r=1.5)" {
		t.Errorf("String() = %q, want %q", got, "circle(r=1.5)")
	}
	if got := fmt.Sprint(Circle{Radius: 2}); got != "circle(r=2.0)" {
		t.Errorf("fmt.Sprint(Circle{Radius: 2}) = %q, want %q", got, "circle(r=2.0)")
	}

	// Scale has a pointer receiver, so it changes c itself.
	c.Scale(2)
	if c.Radius != 3 {
		t.Errorf("after c.Scale(2) on radius 1.5, c.Radius = %g, want 3", c.Radius)
	}
	p := &Circle{Radius: 1}
	p.Scale(0.5)
	if p.Radius != 0.5 {
		t.Errorf("after p.Scale(0.5) on radius 1, p.Radius = %g, want 0.5", p.Radius)
	}
	s = p // a *Circle is a Shape too
	if got := s.Name(); got != "circle" {
		t.Errorf("Name() through *Circle = %q, want %q", got, "circle")
	}
}
