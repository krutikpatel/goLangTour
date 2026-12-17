// Payments is a practice exercise on methods and interfaces.
//
// Fill in the TODOs in money.go, errors.go, methods.go, processor.go and
// report.go, then run:
//
//	go test ./practice/02-payments
//	go run ./practice/02-payments
//
// main.go is already complete: you do not need to change it.
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func main() {
	card := NewCard("4242", Dollars(100, 0))
	gift := NewGiftCard("WELCOME10", Dollars(10, 0))

	// One slice holds three different concrete types, because the element
	// type is the interface. A nil entry and a duplicate are rejected.
	p := NewProcessor()
	for _, m := range []PaymentMethod{card, gift, Cash{}, nil, card} {
		if err := p.Register(m); err != nil {
			fmt.Println("register:", err)
		}
	}
	fmt.Println("methods:", strings.Join(p.Methods(), ", "))

	fmt.Println("\n== Checkout ==")
	orders := []struct {
		method string
		amount Amount
	}{
		{"card *4242", Dollars(42, 50)},
		{"gift card WELCOME10", Dollars(7, 25)},
		{"gift card WELCOME10", Dollars(5, 0)},
		{"cash", Dollars(3, 99)},
		{"paypal", Dollars(1, 0)},
		{"card *4242", Dollars(80, 0)},
		{"cash", Dollars(0, 0)},
		{"card *4242", Dollars(15, 0)},
	}
	for _, o := range orders {
		tx, err := p.Charge(o.method, o.amount)
		var short *InsufficientFundsError
		switch {
		case errors.As(err, &short):
			fmt.Printf("declined: %s is %v short\n", short.Method, short.Need-short.Have)
		case err != nil:
			fmt.Println("error:", err)
		default:
			fmt.Printf("paid #%d: %v with %s\n", tx.ID, tx.Amount, tx.Method)
		}
	}

	fmt.Println("\n== Refunds ==")
	for _, id := range []int{1, 1, 2, 99} {
		if err := p.Refund(id); err != nil {
			fmt.Printf("refund #%d: %v\n", id, err)
		} else {
			fmt.Printf("refund #%d: ok\n", id)
		}
	}

	fmt.Println("\n== Methods ==")
	for _, m := range []PaymentMethod{card, gift, Cash{}} {
		fmt.Println(" ", Describe(m))
	}
	fmt.Println("available:", TotalAvailable(card, gift, Cash{}))

	fmt.Println("\n== Split the bill ==")
	bill := Dollars(10, 0)
	fmt.Println(bill, "three ways:", bill.Split(3))

	fmt.Println("\n== Report ==")
	WriteReport(os.Stdout, p)
}
