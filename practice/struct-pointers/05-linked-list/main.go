// Exercise 05: a linked list, which is built entirely out of struct pointers.
//
// Each Node points to the next one, and the last Node's Next is nil.
// A List holds a pointer to the first node (Head) and its length.
//
// TODO:
//  1. PushFront adds a value to the start of the list.
//  2. PushBack adds a value to the end of the list. Handle the empty list.
//  3. Values returns all values in order, as a slice.
//  4. Reverse reverses the list in place by relinking the Next pointers.
//     Don't build a new list.
//  5. Remove deletes the first node holding v and reports whether it found one.
//
// Check:  go test ./practice/struct-pointers/05-linked-list
package main

import "fmt"

type Node struct {
	Value int
	Next  *Node
}

type List struct {
	Head *Node
	Len  int
}

func (l *List) PushFront(v int) {
	// TODO
}

func (l *List) PushBack(v int) {
	// TODO
}

func (l *List) Values() []int {
	// TODO
	return nil
}

func (l *List) Reverse() {
	// TODO
}

func (l *List) Remove(v int) bool {
	// TODO
	return false
}

func main() {
	var l List // the zero value is an empty list, ready to use
	l.PushBack(2)
	l.PushBack(3)
	l.PushFront(1)
	fmt.Println(l.Values(), l.Len) // [1 2 3] 3

	l.Reverse()
	fmt.Println(l.Values()) // [3 2 1]

	l.Remove(2)
	fmt.Println(l.Values(), l.Len) // [3 1] 2
}
