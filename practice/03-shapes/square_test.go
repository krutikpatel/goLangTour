package main

import (
	"math"
	"testing"
)

// Task 3 test. Run it from this folder (Square reuses Rect from task 1):
//
//	go test -v shape.go rect.go square.go square_test.go

func TestTask3Square(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 0.005 } // equal to 2 decimal places
	sq, err := NewSquare(3)
	if err != nil {
		t.Fatalf("NewSquare(3): unexpected error %v", err)
	}
	// The embedded Rect is a field named after its type.
	if sq.Rect.Width != 3 || sq.Rect.Height != 3 {
		t.Errorf("NewSquare(3).Rect = %+v, want Width 3 and Height 3", sq.Rect)
	}
	// Its fields are promoted, so sq.Width works too.
	if sq.Width != 3 {
		t.Errorf("sq.Width = %g, want 3", sq.Width)
	}

	var s Shape = sq // Area and Perimeter come from Rect, Name from Square
	if got := s.Area(); !near(got, 9) {
		t.Errorf("Area() = %.2f, want 9.00", got)
	}
	if got := s.Perimeter(); !near(got, 12) {
		t.Errorf("Perimeter() = %.2f, want 12.00", got)
	}
	if got := s.Name(); got != "square" {
		t.Errorf("Name() = %q, want %q (Square must declare its own Name)", got, "square")
	}
	if got := sq.Rect.Name(); got != "rect" {
		t.Errorf("sq.Rect.Name() = %q, want %q (don't change Rect.Name)", got, "rect")
	}

	for _, side := range []float64{0, -2} {
		sq, err := NewSquare(side)
		if err == nil {
			t.Errorf("NewSquare(%g): got no error, want one", side)
			continue
		}
		if sq != (Square{}) {
			t.Errorf("NewSquare(%g) returned %+v with the error, want the zero Square{}", side, sq)
		}
	}
	if _, err := NewSquare(0); err != nil && err.Error() != "invalid rect size 0 x 0" {
		t.Errorf("NewSquare(0) error = %q, want %q (pass on NewRect's error)", err.Error(), "invalid rect size 0 x 0")
	}
}
