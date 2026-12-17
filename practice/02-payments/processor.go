package main

import "errors"

// Transaction records one successful charge.
type Transaction struct {
	ID       int    // 1 for the first charge, 2 for the second, and so on
	Method   string // the method's Name()
	Amount   Amount
	Refunded bool
}

// Processor keeps the registered payment methods and the transaction history.
//
// methods is a map from Name() to the method. Its values have the interface
// type PaymentMethod, so one map holds *Card, *GiftCard and Cash side by side.
type Processor struct {
	methods map[string]PaymentMethod
	history []Transaction
}

// NewProcessor returns an empty processor that is ready to use.
//
// TODO (task 7): make the map. The zero value of a map is nil: reading a nil
// map works, but writing to it panics. (A nil slice is fine to append to,
// so history needs nothing.)
func NewProcessor() *Processor {
	return &Processor{}
}

// Register adds a payment method under its Name().
//
//   - m == nil: return ErrNilMethod. (Check this first: calling m.Name() on a
//     nil interface panics.)
//   - a method with the same name is already registered: return
//     ErrDuplicateMethod and keep the old one.
//
// TODO (task 7): use the "comma ok" form, _, ok := p.methods[name].
func (p *Processor) Register(m PaymentMethod) error {
	return errors.New("Register: not implemented")
}

// Methods returns the registered names in alphabetical order.
//
// TODO (task 7): ranging over a map visits keys in random order, so collect
// the keys in a slice and sort it with sort.Strings.
func (p *Processor) Methods() []string {
	return nil
}

// Charge pays amount with the method registered under name, and records it.
//
//   - no such method: return an error that wraps ErrUnknownMethod, like
//     fmt.Errorf("%w: %q", ErrUnknownMethod, name). It prints as
//     unknown payment method: "paypal"
//   - Pay fails: return fmt.Errorf("charge %s: %w", name, err). Because of
//     %w, errors.Is and errors.As still see the original error.
//   - otherwise: append a Transaction with the next ID to p.history and
//     return it.
//
// On error, return the zero Transaction{}.
//
// TODO (task 8)
func (p *Processor) Charge(name string, amount Amount) (Transaction, error) {
	return Transaction{}, errors.New("Charge: not implemented")
}

// Refund refunds the transaction with that ID, in full.
//
//   - no transaction with that ID: return ErrUnknownTransaction.
//   - already refunded: return ErrAlreadyRefunded.
//   - its method is not a Refunder: return ErrNotRefundable.
//   - the method's Refund fails: return that error.
//   - otherwise: mark the transaction as refunded and return nil.
//
// TODO (task 9): use a type assertion, r, ok := m.(Refunder). To mark the
// transaction, assign to p.history[i].Refunded. Setting tx.Refunded on the
// range variable only changes a copy.
func (p *Processor) Refund(id int) error {
	return errors.New("Refund: not implemented")
}

// History returns a copy of all transactions, oldest first.
//
// TODO (task 10): copy the slice so callers cannot change p.history.
func (p *Processor) History() []Transaction {
	return nil
}

// TotalsByMethod adds up the transactions that were not refunded, per method
// name. Methods with no such transactions are left out.
//
// TODO (task 10): make a map and add to it with totals[tx.Method] += ...
// A missing key reads as the zero value, 0, so no "comma ok" check is
// needed.
func (p *Processor) TotalsByMethod() map[string]Amount {
	return nil
}
