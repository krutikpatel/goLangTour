package main

import (
	"math"
	"testing"
)

// Task 4 and 5 tests. Run them from this folder, once tasks 1 to 3 pass
// (main does not have to exist yet):
//
//	go test -v -run 'Task[45]' shape.go rect.go circle.go square.go helpers.go helpers_test.go

func TestTask4Dimensions(t *testing.T) {
	sq, _ := NewSquare(3)
	cases := []struct {
		in   Shape
		want string
	}{
		{Rect{Width: 4, Height: 2}, "4.0 x 2.0"},
		{sq, "side=3.0"},
		{Circle{Radius: 1.5}, "r=1.5"},
		{&Circle{Radius: 2}, "?"}, // a *Circle is not a Circle: falls to default
		{nil, "none"},
	}
	for _, c := range cases {
		if got := Dimensions(c.in); got != c.want {
			t.Errorf("Dimensions(%#v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestTask5TotalAndLargest(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 0.005 } // equal to 2 decimal places
	sq, _ := NewSquare(3)
	shapes := []Shape{Rect{Width: 4, Height: 2}, Circle{Radius: 1.5}, sq, Circle{Radius: 2}}

	if got := TotalArea(shapes); !near(got, 36.63) {
		t.Errorf("TotalArea = %.2f, want 36.63", got)
	}
	if got := TotalArea(nil); got != 0 {
		t.Errorf("TotalArea(nil) = %.2f, want 0", got)
	}

	if got := Largest(shapes); got != (Circle{Radius: 2}) {
		t.Errorf("Largest = %#v, want Circle{Radius: 2}", got)
	}
	// On a tie, keep the first one.
	tie := []Shape{Rect{Width: 2, Height: 2}, sq, Rect{Width: 1, Height: 9}}
	if got := Largest(tie); got != sq {
		t.Errorf("Largest(tie) = %#v, want the first shape with area 9 (the square)", got)
	}
	if got := Largest(nil); got != nil {
		t.Errorf("Largest(nil) = %#v, want nil", got)
	}
}
