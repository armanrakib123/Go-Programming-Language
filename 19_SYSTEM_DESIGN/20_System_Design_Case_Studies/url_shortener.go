package casestudies

import (
	"errors"
	"strings"
	"sync"
)

const base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func EncodeBase62(n uint64) string {
	if n == 0 {
		return "0"
	}
	var b strings.Builder
	for n > 0 {
		b.WriteByte(base62Alphabet[n%62])
		n /= 62
	}
	// রিভার্স করা
	s := []byte(b.String())
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	return string(s)
}

type URLShortener struct {
	mu      sync.RWMutex
	counter uint64
	code2L  map[string]string
}

func NewURLShortener() *URLShortener {
	return &URLShortener{counter: 100000, code2L: make(map[string]string)}
}

func (u *URLShortener) Shorten(longURL string) string {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.counter++
	code := EncodeBase62(u.counter)
	u.code2L[code] = longURL
	return code
}

func (u *URLShortener) Resolve(code string) (string, error) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	url, ok := u.code2L[code]
	if !ok {
		return "", errors.New("short code not found")
	}
	return url, nil
}
