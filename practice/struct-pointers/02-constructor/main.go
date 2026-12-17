// Exercise 02: constructor functions that return a pointer.
//
// It's idiomatic in Go to write NewThing(...) *Thing. Returning a pointer to a
// local variable is perfectly safe: the compiler moves it to the heap.
//
// TODO:
//  1. NewAccount returns a *Account with the given owner and a zero balance.
//  2. Deposit adds amount to the balance. Ignore amounts <= 0.
//  3. Withdraw subtracts amount and returns true, but only if the balance is
//     large enough. Otherwise it leaves the balance alone and returns false.
//  4. Transfer moves amount from `from` to `to` with the same rule as Withdraw.
//
// Check:  go test ./practice/struct-pointers/02-constructor
package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func NewAccount(owner string) *Account {
	// TODO
	return nil
}

func Deposit(a *Account, amount int) {
	// TODO
}

func Withdraw(a *Account, amount int) bool {
	// TODO
	return false
}

func Transfer(from, to *Account, amount int) bool {
	// TODO
	return false
}

func main() {
	alice := NewAccount("alice")
	bob := NewAccount("bob")

	Deposit(alice, 100)
	fmt.Println(Transfer(alice, bob, 30)) // true
	fmt.Println(Transfer(bob, alice, 50)) // false: bob only has 30
	fmt.Println(*alice, *bob)             // {alice 70} {bob 30}
}
