package main

import (
	"reflect"
	"testing"
)

func build(vals ...int) *List {
	l := &List{}
	for _, v := range vals {
		l.PushBack(v)
	}
	return l
}

func check(t *testing.T, l *List, want []int) {
	t.Helper()
	got := l.Values()
	if len(got) == 0 && len(want) == 0 {
		got = want
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Values() = %v, want %v", got, want)
	}
	if l.Len != len(want) {
		t.Errorf("Len = %d, want %d", l.Len, len(want))
	}
}

func TestPush(t *testing.T) {
	l := &List{}
	l.PushBack(2)
	l.PushFront(1)
	l.PushBack(3)
	check(t, l, []int{1, 2, 3})
}

func TestReverse(t *testing.T) {
	l := build(1, 2, 3, 4)
	first := l.Head
	l.Reverse()
	check(t, l, []int{4, 3, 2, 1})
	if first == nil || first.Next != nil {
		t.Error("Reverse should relink the existing nodes (the old head becomes the tail)")
	}

	empty := &List{}
	empty.Reverse()
	check(t, empty, nil)
}

func TestRemove(t *testing.T) {
	l := build(1, 2, 3, 2)
	if !l.Remove(2) {
		t.Fatal("Remove(2) = false, want true")
	}
	check(t, l, []int{1, 3, 2})
	if !l.Remove(1) {
		t.Fatal("Remove(1) (the head) = false, want true")
	}
	check(t, l, []int{3, 2})
	if l.Remove(99) {
		t.Error("Remove(99) = true, want false")
	}
	check(t, l, []int{3, 2})
}
