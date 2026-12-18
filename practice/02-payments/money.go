package main

import (
	"fmt"
)
// Amount is an amount of money in cents. Keeping cents in an integer avoids
// the rounding errors of float64, where 0.1 + 0.2 != 0.3.
//
// Amount is a named type, so it can have methods even though its underlying
// type is int64. You can still add, subtract and compare Amounts with + - <.
type Amount int64

// Dollars builds an Amount from dollars and cents: Dollars(12, 34) is $12.34.
func Dollars(dollars, cents int64) Amount {
	return Amount(dollars*100 + cents)
}

// String formats the amount as dollars: "$12.34", "$0.05" or "-$1.50".
//
// Because Amount has a String() string method, it implements fmt.Stringer,
// so fmt.Println(a), %v and %s print "$12.34" instead of 1234.
//
// TODO (task 1): keep the value receiver. Handle negative amounts.
// Careful: fmt.Sprintf("%v", a) inside String calls String again, forever.
// Format the int64 parts instead: int64(a)/100 and int64(a)%100, with %02d
// for the cents.
func (a Amount) String() string {
	sign := ""
	n := int64(a)	//lesson: useful , avoid direct using a in String() method to prevent infinite recursion
	if n < 0 {
		sign = "-"
		n = -n
	}
	return fmt.Sprintf("%s$%02d.%02d",sign, n/100, n%100)
}

// Split divides the amount into n parts that add up to exactly a, to split a
// bill. Parts differ by at most one cent, and the larger parts come first:
// Dollars(10, 0).Split(3) is [$3.34 $3.33 $3.33].
//
// It returns nil if n < 1. You can assume a is not negative.
//
// TODO (task 2): make a slice of length n, give every part a/n, then hand
// out the a%n leftover cents one at a time from the front.
func (a Amount) Split(n int) []Amount {
	if n < 1 {
		return nil
	}
	parts := make([]Amount, n)
	share := a / Amount(n)
	leftover := int(a % Amount(n))
	for i := range parts {
		parts[i] = share
		if i < leftover {
			parts[i]++
		}
	}
	return parts
}
