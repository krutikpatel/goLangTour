package main

import "fmt"

type Employee struct {
	Name   string
	Salary int
}

type Counter struct{ N int }

func RaiseByIndex(emps []Employee, amount int) {
	for i := range emps {
		emps[i].Salary += amount
	}
}

// The loop variable e is a copy of the POINTER, but it still points to the
// same Employee, so the change is visible to the caller.
func RaisePtrs(emps []*Employee, amount int) {
	for _, e := range emps {
		e.Salary += amount
	}
}

func FindByName(emps []Employee, name string) *Employee {
	for i := range emps {
		if emps[i].Name == name {
			return &emps[i] // address of the slice element, not of a copy
		}
	}
	return nil
}

// m[k].N++ works because m[k] is a pointer. With map[string]Counter it fails
// to compile: map values aren't addressable.
func IncrementAll(m map[string]*Counter) {
	for _, c := range m {
		c.N++
	}
}

func main() {
	emps := []Employee{{"ann", 100}, {"bo", 200}}
	RaiseByIndex(emps, 10)
	if e := FindByName(emps, "bo"); e != nil {
		e.Salary = 999
	}
	fmt.Println(emps)

	ptrs := []*Employee{{"cy", 1}, {"di", 2}}
	RaisePtrs(ptrs, 5)
	fmt.Println(*ptrs[0], *ptrs[1])

	m := map[string]*Counter{"a": {}, "b": {N: 41}}
	IncrementAll(m)
	fmt.Println(*m["a"], *m["b"])
}
