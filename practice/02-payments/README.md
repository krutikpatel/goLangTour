# Practice 2: Payment processor

*Methods and interfaces, with maps and slices along the way.*

You will finish the payment side of a tiny online shop: money that prints itself, three kinds of payment method behind one interface, a processor that charges and refunds, and a report. The code is split across files, and each file builds on the one before:

| File | What it holds | Topics |
|---|---|---|
| `money.go` | `Amount` (cents in an `int64`) with `String` and `Split` | methods on a named type, `fmt.Stringer`, slices |
| `payment.go` | `PaymentMethod`, `Refunder`, `Balancer`, `RefundableMethod`. **Complete, read it first.** | defining interfaces, small interfaces, embedding |
| `errors.go` | Sentinel errors and `InsufficientFundsError` | the `error` interface, custom error types |
| `methods.go` | `Card`, `GiftCard` and `Cash`, which implement the interfaces | pointer vs value receivers, implicit implementation |
| `processor.go` | `Processor` with a `map[string]PaymentMethod` and a `[]Transaction` history | maps of interfaces, comma-ok, type assertions, error wrapping |
| `report.go` | `Describe`, `TotalAvailable`, `WriteReport` | type switches, `io.Writer` |
| `main.go` | A demo checkout. **Already complete, don't change it.** | `errors.As` |
| `payments_test.go` | One test per task. **Don't change it.** | |

All files are in `package main`, so they can use each other's types and functions with no imports.

## Learning objectives

By the end of this exercise you will be able to:

- **Methods:** declare methods on a struct and on a named non-struct type (`type Amount int64`), and call them through values, pointers and interfaces.
- **Value vs pointer receivers:** pick a pointer receiver when a method changes its receiver, explain why `Card` with a value receiver would never run out of money, and explain why only `*Card` (not `Card`) then implements an interface.
- **Interfaces:** define an interface, satisfy it implicitly with no `implements` keyword, store different concrete types in one `map` or slice of interface type, and check implementation at compile time with `var _ I = (*T)(nil)`.
- **Small interfaces:** design one-method interfaces (`Refunder`, `Balancer`), combine them by embedding, and use the standard ones: `fmt.Stringer`, `error` and `io.Writer`.
- **Type assertions and switches:** ask whether a value has extra behaviour with `v, ok := m.(Refunder)`, and read type-specific fields with `switch v := m.(type)`, including the `nil` case.
- **Errors as values:** return sentinel errors, write a custom error type that carries data, wrap errors with `fmt.Errorf("...%w", err)`, and unwrap them with `errors.Is` and `errors.As`.
- **Nil interfaces:** tell a nil interface value from one that holds a nil pointer.
- **Maps and slices:** make a map before writing to it, use the comma-ok form, sort map keys for stable output, sum into a map, and return a copy of a slice.

## How to work

From the repo root:

```sh
go test ./practice/02-payments                  # all tasks
go test ./practice/02-payments -run Task4 -v    # just task 4
go run ./practice/02-payments                   # the demo checkout
```

Every test fails at first. Start by reading `payment.go`, then work through the tasks in order. Each `// TODO (task N)` comment in the code says what to do, and `TestTaskN...` checks it. You are done when `go test` prints `ok` and `go run` prints the output at the bottom of this page.

There are no solutions in this repo, on purpose.

## Tasks

### Methods on your own type (`money.go`)

1. **`String`**: format cents as `$12.34`, `$0.05` or `-$1.50`. Once `Amount` has a `String() string` method it implements `fmt.Stringer`, and every `fmt.Println` in the program prints dollars. Watch out: calling `fmt.Sprintf("%v", a)` inside `String` recurses forever.
2. **`Split`**: split a bill into `n` parts that add up exactly: `$10.00` three ways is `[$3.34 $3.33 $3.33]`. Build the result with `make([]Amount, n)`.

### Errors are an interface too (`errors.go`)

3. **`InsufficientFundsError.Error`**: return `card *4242: insufficient funds: need $80.00, have $57.50`. Any type with an `Error() string` method is an `error`. This one has a pointer receiver, so always return `&InsufficientFundsError{...}`.

### Implementing interfaces (`methods.go`)

4. **`Card`**: `Name`, `Pay`, `Refund` and `Balance`, all with pointer receivers. The test pays twice through a `PaymentMethod` variable and checks the card itself changed. Try it: change `Pay` to `func (c Card) Pay(...)`. What does the compiler say about the checks at the top of the file, and why?
5. **`GiftCard`**: `Name`, `Pay` and `Balance`. It has no `Refund`, so it is a `PaymentMethod` and a `Balancer` but not a `Refunder`. Nothing declares that: it follows from which methods exist.
6. **`Cash`**: `Name` and `Pay` with value receivers. With value receivers both `Cash{}` and `&Cash{}` implement `PaymentMethod`; the test tries both.

### A processor built on interfaces (`processor.go`)

7. **`NewProcessor`, `Register` and `Methods`**: make the map (writing to a nil map panics), reject `nil` and duplicate names with the comma-ok form, and return the names sorted. Question: `var c *Card; p.Register(c)` gets past your `m == nil` check. Why? What happens when `Register` then calls `m.Name()`?
8. **`Charge`**: look up the method, call `Pay`, and record a `Transaction` in the history slice. Wrap errors with `%w` so that `main.go` can still find the `*InsufficientFundsError` with `errors.As`.
9. **`Refund`**: only some methods can refund. Ask with `r, ok := m.(Refunder)` and return `ErrNotRefundable` when the answer is no. Mark the transaction through `p.history[i]`, not the range variable.
10. **`History` and `TotalsByMethod`**: return a copy of the slice, and sum the non-refunded charges into a `map[string]Amount`.

### Looking inside interfaces (`report.go`)

11. **`Describe` and `TotalAvailable`**: a type switch reads fields only one concrete type has (`v.Limit` on `*Card`), with a `case nil` and a `default`. `TotalAvailable` adds up every method that is a `Balancer` and skips the rest.
12. **`WriteReport`**: print the history and totals to any `io.Writer` with `fmt.Fprintf`. `main` passes `os.Stdout`, the test passes a `*strings.Builder`, and your function does not need to know which.

## Expected output

When everything passes, `go run ./practice/02-payments` prints:

```text
register: payment method is nil
register: payment method already registered
methods: card *4242, cash, gift card WELCOME10

== Checkout ==
paid #1: $42.50 with card *4242
paid #2: $7.25 with gift card WELCOME10
declined: gift card WELCOME10 is $2.25 short
paid #3: $3.99 with cash
error: unknown payment method: "paypal"
declined: card *4242 is $22.50 short
error: charge cash: amount must be positive
paid #4: $15.00 with card *4242

== Refunds ==
refund #1: ok
refund #1: transaction already refunded
refund #2: payment method does not support refunds
refund #99: unknown transaction

== Methods ==
  card *4242: $85.00 of $100.00 left
  gift card WELCOME10: $2.75 left
  cash: no limit
available: $87.75

== Split the bill ==
$10.00 three ways: [$3.34 $3.33 $3.33]

== Report ==
#1 card *4242              $42.50 (refunded)
#2 gift card WELCOME10      $7.25
#3 cash                     $3.99
#4 card *4242              $15.00
totals:
  card *4242              $15.00
  cash                     $3.99
  gift card WELCOME10      $7.25
```

## Stretch goals

- Add a `Wallet` type with a `TopUp(Amount)` method that implements `RefundableMethod` and `Balancer`. Register it in `main.go`. Which code in `processor.go` and `report.go` did you have to change? (Only `Describe`, if you want a custom line.)
- Add `func (p *Processor) SplitCharge(amount Amount, names ...string) ([]Transaction, error)` that uses `Amount.Split`. If one part fails, refund the parts already charged where you can. What should happen to a gift card part that cannot be refunded?
- Make `Register` also reject a typed nil like `(*Card)(nil)`. Can you do it without `reflect`? (Hint: a type switch with `case *Card: if v == nil`.)
- Replace `sort.Strings` in `Methods` with `slices.Sorted(maps.Keys(p.methods))`. It needs Go 1.23: bump the `go` line in `go.mod`.
