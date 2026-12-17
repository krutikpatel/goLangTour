package main

import "fmt"

type User struct{ Name string }

type Employee struct {
	Name    string
	Manager *Employee
}

func DisplayName(u *User) string {
	if u == nil || u.Name == "" { // || short-circuits, so u.Name is never read on nil
		return "anonymous"
	}
	return u.Name
}

func ManagerName(e *Employee) string {
	if e == nil || e.Manager == nil {
		return "none"
	}
	return e.Manager.Name
}

func ChainLength(e *Employee) int {
	n := 0
	for ; e != nil; e = e.Manager {
		n++
	}
	return n
}

func main() {
	var nobody *User
	fmt.Println(DisplayName(nobody))
	fmt.Println(DisplayName(&User{Name: "gopher"}))

	ceo := &Employee{Name: "ceo"}
	vp := &Employee{Name: "vp", Manager: ceo}
	dev := &Employee{Name: "dev", Manager: vp}
	fmt.Println(ManagerName(dev), ManagerName(ceo), ChainLength(dev))
}
