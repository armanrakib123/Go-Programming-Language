package fuzztesting

import "testing"

func FuzzParseKV(f *testing.F) {
	f.Add("host=localhost")
	f.Add("bad_line")
	f.Add("=empty_key")
	f.Fuzz(func(t *testing.T, input string) {
		k, _, err := ParseKV(input)
		if err == nil && k == "" {
			t.Fatalf("empty key returned without error for %q", input)
		}
	})
}
