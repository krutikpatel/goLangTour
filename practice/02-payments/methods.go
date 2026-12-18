package main


// These lines check at compile time that each type implements the interfaces
// it should, and cost nothing at run time. Try deleting Card's Refund method:
// the build fails right here with a clear message.
var (
	_ RefundableMethod = (*Card)(nil)
	_ Balancer         = (*Card)(nil)
	_ PaymentMethod    = (*GiftCard)(nil)
	_ Balancer         = (*GiftCard)(nil)
	_ PaymentMethod    = Cash{}
)

// ---------------------------------------------------------------- Card

// Card is a credit card with a spending limit.
type Card struct {
	Last4 string
	Limit Amount
	spent Amount // unexported: only code in this package can touch it
}

// NewCard returns a card with nothing spent yet.
func NewCard(last4 string, limit Amount) *Card {
	return &Card{Last4: last4, Limit: limit}
}

// Name returns "card *" followed by the last four digits: "card *4242".
//
// TODO (task 4)
func (c *Card) Name() string {
	return "card *" + c.Last4
}

// Pay adds amount to what has been spent.
//
//   - amount <= 0: return ErrInvalidAmount.
//   - amount more than Balance(): return &InsufficientFundsError{...} with
//     Method c.Name(), Need amount and Have c.Balance(). Spend nothing.
//   - otherwise: add amount to c.spent and return nil.
//
// TODO (task 4): this has a pointer receiver because it changes c.spent.
// With a value receiver (c Card), Pay would change a copy and the card would
// never run out. Note that a pointer receiver also means only *Card, not
// Card, implements PaymentMethod: see the checks at the top of this file.
func (c *Card) Pay(amount Amount) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > c.Balance() {
		return &InsufficientFundsError{Method: c.Name(), Need: amount, Have: c.Balance()}
	}
	c.spent += amount
	return nil
}

// Refund gives amount back to the card, which lowers c.spent.
//
//   - amount <= 0: return ErrInvalidAmount.
//   - amount more than c.spent: return ErrRefundTooLarge.
//   - otherwise: subtract it and return nil.
//
// TODO (task 4)
func (c *Card) Refund(amount Amount) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > c.spent {
		return ErrRefundTooLarge
	}
	c.spent -= amount
	return nil
}

// Balance returns how much can still be spent: Limit minus spent.
//
// TODO (task 4)
func (c *Card) Balance() Amount {
	return c.Limit - c.spent
}

// ---------------------------------------------------------------- GiftCard

// GiftCard is prepaid. It can pay and it has a balance, but it has no Refund
// method, so it is not a Refunder. The processor has to check for that.
type GiftCard struct {
	Code    string
	balance Amount
}

// NewGiftCard returns a gift card loaded with balance.
func NewGiftCard(code string, balance Amount) *GiftCard {
	return &GiftCard{Code: code, balance: balance}
}

// Name returns "gift card " followed by the code: "gift card WELCOME10".
//
// TODO (task 5)
func (g *GiftCard) Name() string {
	return "gift card " + g.Code
}

// Pay takes amount off the balance, with the same rules as Card.Pay:
// ErrInvalidAmount, then *InsufficientFundsError (Have is the balance),
// then success.
//
// TODO (task 5)
func (g *GiftCard) Pay(amount Amount) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if amount > g.balance {
		return &InsufficientFundsError{Method: g.Name(), Need: amount, Have: g.balance}
	}
	g.balance -= amount
	return nil
}

// Balance returns what is left on the card.
//
// TODO (task 5)
func (g *GiftCard) Balance() Amount {
	return g.balance
}

// ---------------------------------------------------------------- Cash

// Cash has no state at all, so its methods use value receivers. With value
// receivers both Cash{} and &Cash{} implement PaymentMethod.
//
// Cash has no Balance (there is no limit) and no Refund.
type Cash struct{}

// Name returns "cash".
//
// TODO (task 6)
func (Cash) Name() string {
	return "cash"
}

// Pay returns ErrInvalidAmount if amount <= 0, and nil otherwise.
//
// TODO (task 6): the receiver has no name because the method does not use
// it. That is allowed.
func (Cash) Pay(amount Amount) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	return nil
}
