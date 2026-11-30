//go:build ignore

package main

// ============================================================================
// বিষয়: Recovery Strategies (HTTP Middleware বা Worker-এ Panic রিকভার করা)
// ============================================================================
// (ক) কী এবং কেন:
// একটি goroutine-এ uncaught `panic` হলে **পুরো Go প্রসেস ক্র্যাশ করে**!
// তাই প্রোডাকশন HTTP সার্ভার বা Worker Pool-এ সবসময় `defer recover()` +
// `debug.Stack()` লগিং রাখা হয়, যাতে একটি খারাপ রিকোয়েস্ট পুরো সার্ভার না ফেলে।
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/10_Recovery_Strategies.go
// ============================================================================

import (
	"fmt"
	"runtime/debug"
)

func safeExecute(task func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v\nstack:\n%s", r, debug.Stack())
		}
	}()
	task()
	return nil
}

func main() {
	err := safeExecute(func() {
		var nums []int
		_ = nums[5] // index out of range panic!
	})
	if err != nil {
		fmt.Println("সার্ভার ক্র্যাশ না করেই রিকভার করেছে ->", err)
	}
}
