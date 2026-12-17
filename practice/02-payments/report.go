package main

import "io"

// Describe returns a short line about a payment method, using a type switch
// to read details only the concrete type has:
//
//	*Card       card *4242: $57.50 of $100.00 left
//	*GiftCard   gift card WELCOME10: $2.75 left
//	Cash        cash: no limit
//	nil         <nil>
//	anything    its Name()
//
// TODO (task 11): switch v := m.(type) { case *Card: ... }. Inside each case,
// v has that case's type, so v.Limit works for *Card.
// Note the case for *Card, not Card: the map holds pointers.
func Describe(m PaymentMethod) string {
	return ""
}

// TotalAvailable adds up Balance() of every method that is a Balancer, and
// skips the rest (Cash has no balance).
//
// TODO (task 11): use b, ok := m.(Balancer).
func TotalAvailable(methods ...PaymentMethod) Amount {
	return 0
}

// WriteReport writes every transaction, then the totals, to w:
//
//	#1 card *4242              $42.50 (refunded)
//	#2 gift card WELCOME10      $7.25
//	totals:
//	  gift card WELCOME10      $7.25
//
// Use exactly these formats:
//
//	transaction  "#%d %-20s %9s"  then " (refunded)" if refunded, then "\n"
//	header       "totals:\n"
//	total        "  %-20s %9s\n"  in alphabetical order of method name
//
// TODO (task 12): write with fmt.Fprintf(w, ...). w is an io.Writer, a
// one-method interface. main passes os.Stdout and the test passes a
// *strings.Builder: both have a Write method, so both work.
func WriteReport(w io.Writer, p *Processor) {
}
