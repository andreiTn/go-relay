package domain

import "testing"

func TestCents(t *testing.T) {
	if got := Cents(2); got != 10 {
		t.Fatalf("2 units: got %d", got)
	}
	if got := Cents(0); got != 0 {
		t.Fatalf("0 units: got %d", got)
	}
}
