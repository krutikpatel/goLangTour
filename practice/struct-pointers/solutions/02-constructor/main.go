package main

import "fmt"

type Account struct {
	Owner   string
	Balance int
}

func NewAccount(owner string) *Account {
	return &Account{Owner: owner} // escapes to the heap, so this is safe
}

func Deposit(a *Account, amount int) {
	if amount > 0 {
		a.Balance += amount
	}
}

func Withdraw(a *Account, amount int) bool {
	if amount <= 0 || a.Balance < amount {
		return false
	}
	a.Balance -= amount
	return true
}

func Transfer(from, to *Account, amount int) bool {
	if !Withdraw(from, amount) {
		return false
	}
	Deposit(to, amount)
	return true
}

func main() {
	alice := NewAccount("alice")
	bob := NewAccount("bob")
	Deposit(alice, 100)
	fmt.Println(Transfer(alice, bob, 30))
	fmt.Println(Transfer(bob, alice, 50))
	fmt.Println(*alice, *bob)
}
