//go:build ignore

package main

// ============================================================================
// বিষয়: Retry with Exponential Backoff & Full Jitter (Thundering Herd প্রতিরোধ)
// ============================================================================
// (খ) FAANG টিপস:
// সব ক্লায়েন্ট ঠিক 1s, 2s, 4s পর একসাথে retry করলে সার্ভার আবার ক্র্যাশ করে
// (Thundering Herd)। তাই Full Jitter (`rand[0, min(cap, base * 2^attempt)]`)
// ব্যবহার করতে হয়—এবং কেবল idempotent + transient error-েই retry করতে হয়!
//
// (গ) রান করার কমান্ড:
// go run 17_MICROSERVICES_ARCHITECTURE/15_Retry_And_Backoff.go
// ============================================================================

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"
)

func retryWithJitter(ctx context.Context, maxAttempts int, base, maxDelay time.Duration, fn func() error) error {
	var err error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		if attempt == maxAttempts-1 {
			break
		}
		exp := base << attempt
		if exp > maxDelay || exp <= 0 {
			exp = maxDelay
		}
		sleep := time.Duration(rand.Int64N(int64(exp) + 1))
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(sleep):
		}
	}
	return err
}

func main() {
	tries := 0
	err := retryWithJitter(context.Background(), 4, 10*time.Millisecond, 50*time.Millisecond, func() error {
		tries++
		if tries < 3 {
			return errors.New("temporary 503")
		}
		return nil
	})
	fmt.Printf("Succeeded on attempt #%d, err=%v\n", tries, err)
}
