package advunsafe

import "testing"

func TestBytesToStringZeroCopy(t *testing.T) {
	b := []byte("fast-go")
	if got := BytesToStringZeroCopy(b); got != "fast-go" {
		t.Fatalf("got %q", got)
	}
}
