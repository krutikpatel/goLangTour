package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// Run with: go test ./practice/02-payments
// Run one task's tests with, for example: go test ./practice/02-payments -run Task4 -v

// newTestProcessor returns a processor with a $50 card *1111, a $20 gift
// card G1 and cash registered.
func newTestProcessor(t *testing.T) (*Processor, *Card, *GiftCard) {
	t.Helper()
	card := NewCard("1111", Dollars(50, 0))
	gift := NewGiftCard("G1", Dollars(20, 0))
	p := NewProcessor()
	for _, m := range []PaymentMethod{card, gift, Cash{}} {
		if err := p.Register(m); err != nil {
			t.Fatalf("Register(%T): %v", m, err)
		}
	}
	return p, card, gift
}

func mustCharge(t *testing.T, p *Processor, name string, a Amount) Transaction {
	t.Helper()
	tx, err := p.Charge(name, a)
	if err != nil {
		t.Fatalf("Charge(%q, %d): unexpected error %v", name, a, err)
	}
	return tx
}

func TestTask1String(t *testing.T) {
	cases := []struct {
		in   Amount
		want string
	}{
		{Dollars(12, 34), "$12.34"},
		{Dollars(0, 5), "$0.05"},
		{0, "$0.00"},
		{Dollars(1000, 0), "$1000.00"},
		{-150, "-$1.50"},
		{-5, "-$0.05"},
	}
	for _, c := range cases {
		if got := c.in.String(); got != c.want {
			t.Errorf("Amount(%d).String() = %q, want %q", int64(c.in), got, c.want)
		}
	}
	// fmt uses String because Amount implements fmt.Stringer.
	if got := fmt.Sprintf("total %v", Dollars(3, 7)); got != "total $3.07" {
		t.Errorf("Sprintf with %%v = %q, want %q", got, "total $3.07")
	}
}

func TestTask2Split(t *testing.T) {
	cases := []struct {
		in   Amount
		n    int
		want []Amount
	}{
		{Dollars(10, 0), 3, []Amount{334, 333, 333}},
		{Dollars(9, 0), 3, []Amount{300, 300, 300}},
		{5, 4, []Amount{2, 1, 1, 1}},
		{2, 3, []Amount{1, 1, 0}},
		{Dollars(1, 0), 1, []Amount{100}},
		{Dollars(1, 0), 0, nil},
		{Dollars(1, 0), -2, nil},
	}
	for _, c := range cases {
		got := c.in.Split(c.n)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Amount(%d).Split(%d) = %d, want %d", int64(c.in), c.n, got, c.want)
		}
	}
}

func TestTask3InsufficientFundsError(t *testing.T) {
	var err error = &InsufficientFundsError{Method: "card *4242", Need: Dollars(80, 0), Have: Dollars(57, 50)}
	want := "card *4242: insufficient funds: need $80.00, have $57.50"
	if err.Error() != want {
		t.Errorf("Error() = %q, want %q", err.Error(), want)
	}
}

func TestTask4Card(t *testing.T) {
	c := NewCard("4242", Dollars(100, 0))
	if got := c.Name(); got != "card *4242" {
		t.Errorf("Name() = %q, want %q", got, "card *4242")
	}

	// Pay through the interface: the change must reach c.
	var m PaymentMethod = c
	if err := m.Pay(Dollars(30, 0)); err != nil {
		t.Fatalf("Pay($30): %v", err)
	}
	if err := m.Pay(Dollars(20, 0)); err != nil {
		t.Fatalf("Pay($20): %v", err)
	}
	if got := c.Balance(); got != Dollars(50, 0) {
		t.Errorf("after paying $50, Balance() = %d, want %d", got, Dollars(50, 0))
	}

	for _, bad := range []Amount{0, -1} {
		if err := c.Pay(bad); !errors.Is(err, ErrInvalidAmount) {
			t.Errorf("Pay(%d) error = %v, want ErrInvalidAmount", bad, err)
		}
	}

	err := c.Pay(Dollars(60, 0))
	var short *InsufficientFundsError
	if !errors.As(err, &short) {
		t.Fatalf("Pay($60) with $50 left: error = %v, want *InsufficientFundsError", err)
	}
	want := InsufficientFundsError{Method: "card *4242", Need: Dollars(60, 0), Have: Dollars(50, 0)}
	if *short != want {
		t.Errorf("error fields = %+v, want %+v", *short, want)
	}
	if got := c.Balance(); got != Dollars(50, 0) {
		t.Errorf("a failed Pay changed the balance to %d", got)
	}
	if err := c.Pay(Dollars(50, 0)); err != nil {
		t.Errorf("paying exactly the balance: %v", err)
	}

	if err := c.Refund(Dollars(30, 0)); err != nil {
		t.Fatalf("Refund($30): %v", err)
	}
	if got := c.Balance(); got != Dollars(30, 0) {
		t.Errorf("after refund, Balance() = %d, want %d", got, Dollars(30, 0))
	}
	if err := c.Refund(Dollars(71, 0)); !errors.Is(err, ErrRefundTooLarge) {
		t.Errorf("Refund($71) with $70 spent: error = %v, want ErrRefundTooLarge", err)
	}
	if err := c.Refund(0); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("Refund(0) error = %v, want ErrInvalidAmount", err)
	}
}

func TestTask5GiftCard(t *testing.T) {
	g := NewGiftCard("WELCOME10", Dollars(10, 0))
	if got := g.Name(); got != "gift card WELCOME10" {
		t.Errorf("Name() = %q, want %q", got, "gift card WELCOME10")
	}
	var m PaymentMethod = g
	if err := m.Pay(Dollars(7, 25)); err != nil {
		t.Fatalf("Pay($7.25): %v", err)
	}
	if got := g.Balance(); got != Dollars(2, 75) {
		t.Errorf("Balance() = %d, want %d", got, Dollars(2, 75))
	}
	if err := g.Pay(-3); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("Pay(-3) error = %v, want ErrInvalidAmount", err)
	}
	var short *InsufficientFundsError
	if err := g.Pay(Dollars(5, 0)); !errors.As(err, &short) {
		t.Fatalf("Pay($5) with $2.75 left: error = %v, want *InsufficientFundsError", err)
	}
	if short.Have != Dollars(2, 75) || short.Need != Dollars(5, 0) || short.Method != "gift card WELCOME10" {
		t.Errorf("error fields = %+v", *short)
	}
	if got := g.Balance(); got != Dollars(2, 75) {
		t.Errorf("a failed Pay changed the balance to %d", got)
	}
	// A gift card is not a Refunder.
	if _, ok := m.(Refunder); ok {
		t.Errorf("*GiftCard should not implement Refunder")
	}
}

func TestTask6Cash(t *testing.T) {
	for _, m := range []PaymentMethod{Cash{}, &Cash{}} {
		if got := m.Name(); got != "cash" {
			t.Errorf("%T Name() = %q, want %q", m, got, "cash")
		}
		if err := m.Pay(Dollars(1000000, 0)); err != nil {
			t.Errorf("%T Pay: %v", m, err)
		}
		if err := m.Pay(0); !errors.Is(err, ErrInvalidAmount) {
			t.Errorf("%T Pay(0) error = %v, want ErrInvalidAmount", m, err)
		}
	}
}

func TestTask7Register(t *testing.T) {
	p := NewProcessor()
	card := NewCard("1111", Dollars(50, 0))
	if err := p.Register(card); err != nil {
		t.Fatalf("Register(card): %v", err)
	}
	if err := p.Register(Cash{}); err != nil {
		t.Fatalf("Register(Cash{}): %v", err)
	}
	if err := p.Register(NewGiftCard("ZZ", 100)); err != nil {
		t.Fatalf("Register(gift): %v", err)
	}
	if err := p.Register(NewCard("1111", Dollars(9, 0))); !errors.Is(err, ErrDuplicateMethod) {
		t.Errorf("registering a second card *1111: error = %v, want ErrDuplicateMethod", err)
	}
	if err := p.Register(nil); !errors.Is(err, ErrNilMethod) {
		t.Errorf("Register(nil) error = %v, want ErrNilMethod", err)
	}
	want := []string{"card *1111", "cash", "gift card ZZ"}
	if got := p.Methods(); !reflect.DeepEqual(got, want) {
		t.Errorf("Methods() = %q, want %q", got, want)
	}
}

func TestTask8Charge(t *testing.T) {
	p, card, _ := newTestProcessor(t)

	tx := mustCharge(t, p, "card *1111", Dollars(20, 0))
	want := Transaction{ID: 1, Method: "card *1111", Amount: Dollars(20, 0)}
	if tx != want {
		t.Errorf("first charge = %+v, want %+v", tx, want)
	}
	if got := card.Balance(); got != Dollars(30, 0) {
		t.Errorf("card balance = %d, want %d", got, Dollars(30, 0))
	}
	if tx := mustCharge(t, p, "cash", 5); tx.ID != 2 {
		t.Errorf("second charge ID = %d, want 2", tx.ID)
	}

	tx, err := p.Charge("paypal", 100)
	if !errors.Is(err, ErrUnknownMethod) {
		t.Errorf("unknown method: error = %v, want one wrapping ErrUnknownMethod", err)
	}
	if err != nil && !strings.Contains(err.Error(), `"paypal"`) {
		t.Errorf("error %q should name the method", err)
	}
	if tx != (Transaction{}) {
		t.Errorf("on error, got %+v, want the zero Transaction", tx)
	}

	_, err = p.Charge("card *1111", Dollars(31, 0))
	var short *InsufficientFundsError
	if !errors.As(err, &short) {
		t.Fatalf("over the limit: error = %v, want one wrapping *InsufficientFundsError", err)
	}
	if !strings.HasPrefix(err.Error(), "charge card *1111: ") {
		t.Errorf("error %q should start with %q", err, "charge card *1111: ")
	}
	if _, err := p.Charge("cash", 0); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("Charge 0: error = %v, want one wrapping ErrInvalidAmount", err)
	}

	// Failed charges are not recorded, so the next ID is 3.
	if tx := mustCharge(t, p, "gift card G1", 1); tx.ID != 3 {
		t.Errorf("third successful charge ID = %d, want 3", tx.ID)
	}
}

func TestTask9Refund(t *testing.T) {
	p, card, gift := newTestProcessor(t)
	mustCharge(t, p, "card *1111", Dollars(20, 0))  // #1
	mustCharge(t, p, "gift card G1", Dollars(5, 0)) // #2
	mustCharge(t, p, "cash", Dollars(1, 0))         // #3

	if err := p.Refund(1); err != nil {
		t.Fatalf("Refund(1): %v", err)
	}
	if got := card.Balance(); got != Dollars(50, 0) {
		t.Errorf("card balance after refund = %d, want %d", got, Dollars(50, 0))
	}
	if err := p.Refund(1); !errors.Is(err, ErrAlreadyRefunded) {
		t.Errorf("second Refund(1): error = %v, want ErrAlreadyRefunded", err)
	}
	if err := p.Refund(2); !errors.Is(err, ErrNotRefundable) {
		t.Errorf("Refund of a gift card charge: error = %v, want ErrNotRefundable", err)
	}
	if got := gift.Balance(); got != Dollars(15, 0) {
		t.Errorf("gift balance = %d, want %d", got, Dollars(15, 0))
	}
	if err := p.Refund(3); !errors.Is(err, ErrNotRefundable) {
		t.Errorf("Refund of a cash charge: error = %v, want ErrNotRefundable", err)
	}
	if err := p.Refund(42); !errors.Is(err, ErrUnknownTransaction) {
		t.Errorf("Refund(42): error = %v, want ErrUnknownTransaction", err)
	}
	// The failed refunds must not mark #2 as refunded.
	if err := p.Refund(2); !errors.Is(err, ErrNotRefundable) {
		t.Errorf("second Refund(2): error = %v, want ErrNotRefundable (not ErrAlreadyRefunded)", err)
	}
}

func TestTask10HistoryAndTotals(t *testing.T) {
	p, _, _ := newTestProcessor(t)
	mustCharge(t, p, "card *1111", Dollars(20, 0)) // #1
	mustCharge(t, p, "cash", Dollars(3, 0))        // #2
	mustCharge(t, p, "card *1111", Dollars(5, 50)) // #3
	mustCharge(t, p, "card *1111", Dollars(1, 0))  // #4
	if err := p.Refund(4); err != nil {
		t.Fatalf("Refund(4): %v", err)
	}

	h := p.History()
	want := []Transaction{
		{1, "card *1111", Dollars(20, 0), false},
		{2, "cash", Dollars(3, 0), false},
		{3, "card *1111", Dollars(5, 50), false},
		{4, "card *1111", Dollars(1, 0), true},
	}
	if !reflect.DeepEqual(h, want) {
		t.Fatalf("History() = %+v, want %+v", h, want)
	}
	h[0].Amount = 0
	if p.History()[0].Amount != Dollars(20, 0) {
		t.Errorf("changing the slice from History() changed the processor: return a copy")
	}

	totals := p.TotalsByMethod()
	wantTotals := map[string]Amount{"card *1111": Dollars(25, 50), "cash": Dollars(3, 0)}
	if !reflect.DeepEqual(totals, wantTotals) {
		t.Errorf("TotalsByMethod() = %v, want %v", totals, wantTotals)
	}
}

func TestTask11Describe(t *testing.T) {
	card := NewCard("4242", Dollars(100, 0))
	gift := NewGiftCard("WELCOME10", Dollars(10, 0))
	if err := card.Pay(Dollars(42, 50)); err != nil {
		t.Fatalf("card.Pay: %v", err)
	}
	if err := gift.Pay(Dollars(7, 25)); err != nil {
		t.Fatalf("gift.Pay: %v", err)
	}
	cases := []struct {
		m    PaymentMethod
		want string
	}{
		{card, "card *4242: $57.50 of $100.00 left"},
		{gift, "gift card WELCOME10: $2.75 left"},
		{Cash{}, "cash: no limit"},
		{nil, "<nil>"},
		{otherMethod{}, "voucher"},
	}
	for _, c := range cases {
		if got := Describe(c.m); got != c.want {
			t.Errorf("Describe(%T) = %q, want %q", c.m, got, c.want)
		}
	}

	if got := TotalAvailable(card, gift, Cash{}); got != Dollars(60, 25) {
		t.Errorf("TotalAvailable = %d, want %d", got, Dollars(60, 25))
	}
	if got := TotalAvailable(); got != 0 {
		t.Errorf("TotalAvailable() = %d, want 0", got)
	}
}

// otherMethod is a PaymentMethod that Describe has no case for.
type otherMethod struct{}

func (otherMethod) Name() string     { return "voucher" }
func (otherMethod) Pay(Amount) error { return nil }

func TestTask12WriteReport(t *testing.T) {
	p, _, _ := newTestProcessor(t)
	mustCharge(t, p, "card *1111", Dollars(42, 50))  // #1
	mustCharge(t, p, "gift card G1", Dollars(7, 25)) // #2
	mustCharge(t, p, "cash", Dollars(3, 99))         // #3
	if err := p.Refund(1); err != nil {
		t.Fatalf("Refund(1): %v", err)
	}

	var b strings.Builder
	WriteReport(&b, p)
	want := "" +
		"#1 card *1111              $42.50 (refunded)\n" +
		"#2 gift card G1             $7.25\n" +
		"#3 cash                     $3.99\n" +
		"totals:\n" +
		"  cash                     $3.99\n" +
		"  gift card G1             $7.25\n"
	if got := b.String(); got != want {
		t.Errorf("WriteReport wrote:\n%s\nwant:\n%s", got, want)
	}
}
