package main

import "testing"

func TestDisplayName(t *testing.T) {
	cases := []struct {
		in   *User
		want string
	}{
		{nil, "anonymous"},
		{&User{}, "anonymous"},
		{&User{Name: "gopher"}, "gopher"},
	}
	for _, c := range cases {
		if got := DisplayName(c.in); got != c.want {
			t.Errorf("DisplayName(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestManagerAndChain(t *testing.T) {
	ceo := &Employee{Name: "ceo"}
	vp := &Employee{Name: "vp", Manager: ceo}
	dev := &Employee{Name: "dev", Manager: vp}

	if got := ManagerName(dev); got != "vp" {
		t.Errorf("ManagerName(dev) = %q, want vp", got)
	}
	if got := ManagerName(ceo); got != "none" {
		t.Errorf("ManagerName(ceo) = %q, want none", got)
	}
	if got := ManagerName(nil); got != "none" {
		t.Errorf("ManagerName(nil) = %q, want none", got)
	}
	if got := ChainLength(dev); got != 3 {
		t.Errorf("ChainLength(dev) = %d, want 3", got)
	}
	if got := ChainLength(nil); got != 0 {
		t.Errorf("ChainLength(nil) = %d, want 0", got)
	}
}
