// Exercise 04: the range-copy gotcha, and slices/maps of pointers.
//
// In `for _, e := range emps`, e is a COPY of each element. Changing e.Salary
// does not change the slice. Here are three ways to fix that:
//   - index into the slice:      emps[i].Salary = ...
//   - take the element address:  e := &emps[i]
//   - store pointers:            []*Employee
//
// TODO:
//  1. Run main as-is and see that RaiseBroken does nothing. Work out why.
//  2. Implement RaiseByIndex([]Employee) so it really changes the slice.
//  3. Implement RaisePtrs([]*Employee). Here a plain `for _, e := range` works. Why?
//  4. Implement FindByName: it returns a pointer INTO the slice (not a copy),
//     so the caller can edit the found employee. Return nil if not found.
//  5. Implement IncrementAll for a map[string]*Counter. (Note that
//     m["k"].N++ compiles for map[string]*Counter but not for
//     map[string]Counter. Try it!)
//
// Check:  go test ./practice/struct-pointers/04-range-gotcha
package main

import "fmt"

type Employee struct {
	Name   string
	Salary int
}

type Counter struct {
	N int
}

// RaiseBroken looks right but does nothing. Leave it as it is.
func RaiseBroken(emps []Employee, amount int) {
	for _, e := range emps {
		e.Salary += amount
	}
}

func RaiseByIndex(emps []Employee, amount int) {
	// TODO
}

func RaisePtrs(emps []*Employee, amount int) {
	// TODO
}

func FindByName(emps []Employee, name string) *Employee {
	// TODO
	return nil
}

func IncrementAll(m map[string]*Counter) {
	// TODO
}

func main() {
	emps := []Employee{{"ann", 100}, {"bo", 200}}

	RaiseBroken(emps, 10)
	fmt.Println("after RaiseBroken:", emps)

	RaiseByIndex(emps, 10)
	fmt.Println("after RaiseByIndex:", emps)

	if e := FindByName(emps, "bo"); e != nil {
		e.Salary = 999
	}
	fmt.Println("after FindByName edit:", emps)

	ptrs := []*Employee{{"cy", 1}, {"di", 2}}
	RaisePtrs(ptrs, 5)
	fmt.Println("after RaisePtrs:", *ptrs[0], *ptrs[1])

	m := map[string]*Counter{"a": {}, "b": {N: 41}}
	IncrementAll(m)
	fmt.Println("counters:", *m["a"], *m["b"])
}
