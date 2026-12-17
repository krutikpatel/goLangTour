// Exercise 03: nil struct pointers.
//
// A *T can be nil. Reading a field through a nil pointer (p.Name) panics with
// "invalid memory address or nil pointer dereference".
//
// TODO:
//  1. DisplayName returns u.Name, or "anonymous" if u is nil or the name is "".
//  2. ManagerName returns the name of e's manager, or "none" if e is nil or
//     has no manager. (Employee.Manager is itself a *Employee.)
//  3. ChainLength returns how many people are in the chain e -> manager ->
//     manager's manager ... (0 for a nil e).
//  4. Uncomment the line in main marked PANIC, run it, read the error, then
//     comment it out again.
//
// Check:  go test ./practice/struct-pointers/03-nil-pointers
package main

import "fmt"

type User struct {
	Name string
}

type Employee struct {
	Name    string
	Manager *Employee
}

func DisplayName(u *User) string {
	// TODO
	return ""
}

func ManagerName(e *Employee) string {
	// TODO
	return ""
}

func ChainLength(e *Employee) int {
	// TODO
	return 0
}

func main() {
	var nobody *User
	fmt.Println(DisplayName(nobody))
	fmt.Println(DisplayName(&User{Name: "gopher"}))

	ceo := &Employee{Name: "ceo"}
	vp := &Employee{Name: "vp", Manager: ceo}
	dev := &Employee{Name: "dev", Manager: vp}
	fmt.Println(ManagerName(dev), ManagerName(ceo), ChainLength(dev))

	// fmt.Println(nobody.Name) // PANIC
}
