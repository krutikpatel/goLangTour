package main

import "testing"

func TestMoveCopy(t *testing.T) {
	a := Point{1, 2}
	b := MoveCopy(a, 3, 4)
	if b != (Point{4, 6}) {
		t.Errorf("MoveCopy returned %v, want {4 6}", b)
	}
	if a != (Point{1, 2}) {
		t.Errorf("MoveCopy changed the original to %v", a)
	}
}

func TestMove(t *testing.T) {
	a := Point{1, 2}
	Move(&a, 3, -4)
	if a != (Point{4, -2}) {
		t.Errorf("after Move a = %v, want {4 -2}", a)
	}
}

func TestSwap(t *testing.T) {
	a := Point{7, 9}
	Swap(&a)
	if a != (Point{9, 7}) {
		t.Errorf("after Swap a = %v, want {9 7}", a)
	}
}
