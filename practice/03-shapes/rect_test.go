package main

import (
	"math"
	"testing"
)

// Task 1 test. Run it from this folder, before the other files exist:
//
//	go test -v shape.go rect.go rect_test.go

func TestTask1Rect(t *testing.T) {
	near := func(a, b float64) bool { return math.Abs(a-b) < 0.005 } // equal to 2 decimal places
	r, err := NewRect(4, 2)
	if err != nil {
		t.Fatalf("NewRect(4, 2): unexpected error %v", err)
	}
	if r.Width != 4 || r.Height != 2 {
		t.Errorf("NewRect(4, 2) = %+v, want Width 4 and Height 2", r)
	}

	// A Rect must be usable as a Shape, through the interface.
	var s Shape = r
	if got := s.Area(); !near(got, 8) {
		t.Errorf("Area() = %.2f, want 8.00", got)
	}
	if got := s.Perimeter(); !near(got, 12) {
		t.Errorf("Perimeter() = %.2f, want 12.00", got)
	}
	if got := s.Name(); got != "rect" {
		t.Errorf("Name() = %q, want %q", got, "rect")
	}

	bad := []struct{ w, h float64 }{{0, 5}, {3, 0}, {-1, 2}, {2, -1}}
	for _, b := range bad {
		r, err := NewRect(b.w, b.h)
		if err == nil {
			t.Errorf("NewRect(%g, %g): got no error, want one", b.w, b.h)
			continue
		}
		if r != (Rect{}) {
			t.Errorf("NewRect(%g, %g) returned %+v with the error, want the zero Rect{}", b.w, b.h, r)
		}
	}
	if _, err := NewRect(0, 5); err != nil && err.Error() != "invalid rect size 0 x 5" {
		t.Errorf("NewRect(0, 5) error = %q, want %q", err.Error(), "invalid rect size 0 x 5")
	}
}
