package main

// PaymentMethod is anything that can pay. A type implements it just by having
// these two methods. There is no "implements" keyword: the compiler checks
// the method set.
type PaymentMethod interface {
	// Name identifies the method, for example "card *4242". The processor
	// uses it as a map key, so it must be unique.
	Name() string

	// Pay takes amount from the method. It returns ErrInvalidAmount if
	// amount is not positive, or an *InsufficientFundsError if the method
	// cannot cover it. A failed payment changes nothing.
	Pay(amount Amount) error
}

// Refunder is implemented by methods that can take money back.
//
// Not every PaymentMethod is a Refunder. Ask at run time with a type
// assertion:
//
//	r, ok := m.(Refunder)
type Refunder interface {
	Refund(amount Amount) error
}

// Balancer is implemented by methods that know how much money is left.
type Balancer interface {
	Balance() Amount
}

// RefundableMethod combines two interfaces by embedding them. A type
// implements it if it has all three methods: Name, Pay and Refund.
type RefundableMethod interface {
	PaymentMethod
	Refunder
}

// Small interfaces, like the one-method Refunder and Balancer, are idiomatic
// Go. The standard library is full of them: fmt.Stringer, error, io.Writer.
// This exercise uses all three.
