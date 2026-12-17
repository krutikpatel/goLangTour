package main

import "testing"

func TestRaiseByIndex(t *testing.T) {
	emps := []Employee{{"a", 100}, {"b", 200}}
	RaiseByIndex(emps, 10)
	if emps[0].Salary != 110 || emps[1].Salary != 210 {
		t.Errorf("got %v, want salaries 110 and 210", emps)
	}
}

func TestRaisePtrs(t *testing.T) {
	a, b := &Employee{"a", 1}, &Employee{"b", 2}
	RaisePtrs([]*Employee{a, b}, 5)
	if a.Salary != 6 || b.Salary != 7 {
		t.Errorf("got %v %v, want salaries 6 and 7", *a, *b)
	}
}

func TestFindByName(t *testing.T) {
	emps := []Employee{{"a", 1}, {"b", 2}}
	e := FindByName(emps, "b")
	if e == nil {
		t.Fatal("FindByName(b) returned nil")
	}
	e.Salary = 42
	if emps[1].Salary != 42 {
		t.Error("FindByName returned a pointer to a copy, not into the slice")
	}
	if FindByName(emps, "zzz") != nil {
		t.Error("FindByName(zzz) should return nil")
	}
}

func TestIncrementAll(t *testing.T) {
	m := map[string]*Counter{"a": {}, "b": {N: 41}}
	IncrementAll(m)
	if m["a"].N != 1 || m["b"].N != 42 {
		t.Errorf("got a=%d b=%d, want 1 and 42", m["a"].N, m["b"].N)
	}
}
