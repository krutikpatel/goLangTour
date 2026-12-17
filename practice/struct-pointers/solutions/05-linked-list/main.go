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
	l.Head = &Node{Value: v, Next: l.Head}
	l.Len++
}

func (l *List) PushBack(v int) {
	n := &Node{Value: v}
	l.Len++
	if l.Head == nil {
		l.Head = n
		return
	}
	cur := l.Head
	for cur.Next != nil {
		cur = cur.Next
	}
	cur.Next = n
}

func (l *List) Values() []int {
	var out []int
	for n := l.Head; n != nil; n = n.Next {
		out = append(out, n.Value)
	}
	return out
}

func (l *List) Reverse() {
	var prev *Node
	cur := l.Head
	for cur != nil {
		next := cur.Next
		cur.Next = prev
		prev, cur = cur, next
	}
	l.Head = prev
}

// Remove walks a pointer to the link (**Node), so removing the head needs no
// special case.
func (l *List) Remove(v int) bool {
	for link := &l.Head; *link != nil; link = &(*link).Next {
		if (*link).Value == v {
			*link = (*link).Next
			l.Len--
			return true
		}
	}
	return false
}

func main() {
	var l List
	l.PushBack(2)
	l.PushBack(3)
	l.PushFront(1)
	fmt.Println(l.Values(), l.Len)
	l.Reverse()
	fmt.Println(l.Values())
	l.Remove(2)
	fmt.Println(l.Values(), l.Len)
}
