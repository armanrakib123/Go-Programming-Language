//go:build ignore

package main

// ============================================================================
// বিষয়: `errors.As` (এরর চেইন থেকে নির্দিষ্ট Struct টাইপ এক্সট্র্যাক্ট করা)
// ============================================================================
// (ক) কী এবং কেন:
// যখন এররের ভেতর থেকে HTTP status code, Retry-After সময় বা Field নাম পড়তে হয়,
// তখন `var target *HTTPError; if errors.As(err, &target)` ব্যবহার করা হয়।
// (এটি টাইপ অ্যাসার্শনের চেয়ে ভালো কারণ এটি wrap করা চেইনের ভেতর থেকেও খুঁজে আনে।)
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/06_Errors_As.go
// ============================================================================

import (
	"errors"
	"fmt"
)

type RateLimitError struct {
	RetryAfterSec int
	Endpoint      string
}

func (r *RateLimitError) Error() string {
	return fmt.Sprintf("rate limit hit on %s, retry after %ds", r.Endpoint, r.RetryAfterSec)
}

func callExternalAPI() error {
	return fmt.Errorf("upstream gateway: %w", &RateLimitError{RetryAfterSec: 30, Endpoint: "/v1/pay"})
}

func main() {
	err := callExternalAPI()
	var rlErr *RateLimitError
	if errors.As(err, &rlErr) {
		fmt.Printf("সিস্টেম ধরেছে: %s-এ %d সেকেন্ড পর আবার চেষ্টা করতে হবে।\n",
			rlErr.Endpoint, rlErr.RetryAfterSec)
	}
}
