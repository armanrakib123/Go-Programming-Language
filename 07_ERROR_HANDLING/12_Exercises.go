//go:build ignore

package main

// ============================================================================
// বিষয়: Error Handling অনুশীলনী (Retryable Error Classification)
// ============================================================================
// (ক) অনুশীলনী:
// HTTP/RPC কল থেকে আসা এরর retryable নাকি fatal তা `errors.Is` / `errors.As`
// দিয়ে শনাক্ত করে অটোমেটিক retry ডিসিশন নেওয়া।
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/12_Exercises.go
// ============================================================================

import (
	"errors"
	"fmt"
)

type TransientError struct {
	Code int
	Msg  string
}

func (t *TransientError) Error() string {
	return fmt.Sprintf("transient(%d): %s", t.Code, t.Msg)
}

func isRetryable(err error) bool {
	var te *TransientError
	return errors.As(err, &te) && (te.Code == 429 || te.Code >= 500)
}

func main() {
	e1 := fmt.Errorf("payment svc: %w", &TransientError{Code: 503, Msg: "unavailable"})
	e2 := fmt.Errorf("payment svc: %w", &TransientError{Code: 400, Msg: "bad card"})

	fmt.Println("e1 retryable?", isRetryable(e1))
	fmt.Println("e2 retryable?", isRetryable(e2))
}
