package casestudies

import "testing"

func TestURLShortener(t *testing.T) {
	s := NewURLShortener()
	code := s.Shorten("https://careers.google.com")
	got, err := s.Resolve(code)
	if err != nil || got != "https://careers.google.com" {
		t.Fatalf("resolve failed: got=%q err=%v", got, err)
	}
}
