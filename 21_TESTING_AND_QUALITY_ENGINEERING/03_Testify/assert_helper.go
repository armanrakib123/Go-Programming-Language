package testifypattern

import "testing"

func RequireEqual[T comparable](t *testing.T, want, got T) {
	t.Helper()
	if want != got {
		t.Fatalf("mismatch: want=%v, got=%v", want, got)
	}
}
