package memprof

import "testing"

func TestFormatWithPool(t *testing.T) {
	if got := FormatWithPool("ok"); got != "MSG:ok" {
		t.Fatalf("got %q", got)
	}
}
