//go:build ignore

package main

// ============================================================================
// বিষয়: Error Wrapping (`%w`, `errors.Unwrap`, ও `errors.Join`)
// ============================================================================
// (ক) কী এবং কেন:
// কল-স্ট্যাকের প্রতিটি লেয়ারে (Repo -> Service -> Handler) অর্থবহ কনটেক্সট যোগ
// করে এরর উপরে পাঠানোই হলো idiomatic Go error handling। Go 1.20+ থেকে
// `errors.Join(err1, err2)` ও একাধিক `%w` দিয়ে মাল্টি-এরর ট্রি সাপোর্টেড!
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/04_Error_Wrapping.go
// ============================================================================

import (
	"errors"
	"fmt"
)

var (
	ErrTimeout   = errors.New("timeout")
	ErrCacheMiss = errors.New("cache miss")
)

func multiFail() error {
	return errors.Join(ErrCacheMiss, fmt.Errorf("db call: %w", ErrTimeout))
}

func main() {
	err := multiFail()
	fmt.Println("Joined error:\n", err)
	fmt.Println("Has ErrCacheMiss?", errors.Is(err, ErrCacheMiss))
	fmt.Println("Has ErrTimeout?", errors.Is(err, ErrTimeout))
}
