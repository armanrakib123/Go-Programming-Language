package unittesting

import "testing"

func assertNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDivideSafe(t *testing.T) {
	t.Parallel()
	got, err := DivideSafe(10, 2)
	assertNoErr(t, err)
	if got != 5 {
		t.Fatalf("want 5, got %v", got)
	}
	if _, err := DivideSafe(10, 0); err == nil {
		t.Fatal("expected error on zero divisor")
	}
}
