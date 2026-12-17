package main

import "testing"

func TestNewAccount(t *testing.T) {
	a := NewAccount("alice")
	if a == nil {
		t.Fatal("NewAccount returned nil")
	}
	if a.Owner != "alice" || a.Balance != 0 {
		t.Errorf("NewAccount = %+v, want {Owner:alice Balance:0}", *a)
	}
	if b := NewAccount("alice"); a == b {
		t.Error("two NewAccount calls returned the same pointer")
	}
}

func TestDepositWithdraw(t *testing.T) {
	a := NewAccount("x")
	Deposit(a, 50)
	Deposit(a, -10)
	if a.Balance != 50 {
		t.Fatalf("balance = %d, want 50 (negative deposits are ignored)", a.Balance)
	}
	if !Withdraw(a, 20) || a.Balance != 30 {
		t.Errorf("Withdraw(20): balance = %d, want 30", a.Balance)
	}
	if Withdraw(a, 31) || a.Balance != 30 {
		t.Errorf("an overdraw should fail and leave the balance at 30, got %d", a.Balance)
	}
}

func TestTransfer(t *testing.T) {
	a, b := NewAccount("a"), NewAccount("b")
	Deposit(a, 100)
	if !Transfer(a, b, 40) {
		t.Fatal("Transfer(40) should succeed")
	}
	if a.Balance != 60 || b.Balance != 40 {
		t.Errorf("balances = %d/%d, want 60/40", a.Balance, b.Balance)
	}
	if Transfer(b, a, 41) {
		t.Error("Transfer(41) from a balance of 40 should fail")
	}
	if a.Balance != 60 || b.Balance != 40 {
		t.Errorf("a failed transfer changed the balances: %d/%d", a.Balance, b.Balance)
	}
}
