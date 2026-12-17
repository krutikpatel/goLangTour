package main

import "errors"

// Sentinel errors. Compare against them with errors.Is, which also finds
// them inside errors wrapped with fmt.Errorf("...%w...", err).
var (
	ErrInvalidAmount      = errors.New("amount must be positive")
	ErrRefundTooLarge     = errors.New("refund is larger than the amount spent")
	ErrNilMethod          = errors.New("payment method is nil")
	ErrDuplicateMethod    = errors.New("payment method already registered")
	ErrUnknownMethod      = errors.New("unknown payment method")
	ErrUnknownTransaction = errors.New("unknown transaction")
	ErrAlreadyRefunded    = errors.New("transaction already refunded")
	ErrNotRefundable      = errors.New("payment method does not support refunds")
)

// InsufficientFundsError is returned when a method cannot cover a payment.
// Unlike the sentinel errors above, it carries data. Callers get at it with
// errors.As (see main.go).
type InsufficientFundsError struct {
	Method string // the method's Name()
	Need   Amount // the amount asked for
	Have   Amount // what was available
}

// Error implements the built-in error interface:
//
//	type error interface { Error() string }
//
// It returns, for example:
//
//	card *4242: insufficient funds: need $80.00, have $57.50
//
// TODO (task 3): use fmt.Sprintf. Amount's String method formats the money
// for you with %s or %v.
//
// The receiver is a pointer, so *InsufficientFundsError implements error and
// the plain struct value does not. That is why Pay must return
// &InsufficientFundsError{...}, and why main.go passes a
// *InsufficientFundsError variable to errors.As.
func (e *InsufficientFundsError) Error() string {
	return ""
}
