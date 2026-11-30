//go:build ignore

package main

// ============================================================================
// বিষয়: Pipeline Pattern (ধাপে ধাপে স্ট্রিমিং ডেটা প্রসেসিং)
// ============================================================================
// (ক) কী এবং কেন:
// Pipeline মানে এক ধাপের আউটপুট চ্যানেল পরের ধাপের ইনপুট চ্যানেল হিসেবে কাজ করা।
// `context.Context` যুক্ত করলে ডাউনস্ট্রিম ক্রেতা কাজ থামিয়ে দিলে পুরো আপস্ট্রিম পাইপলাইন
// সাথে সাথে বন্ধ হয় (কোনো goroutine leak হয় না)।
//
// (গ) রান করার কমান্ড:
// go run 11_CONCURRENCY_AND_PARALLELISM/22_Pipeline_Pattern.go
// ============================================================================

import (
	"context"
	"fmt"
)

func source(ctx context.Context, nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, n := range nums {
			select {
			case <-ctx.Done():
				return
			case out <- n:
			}
		}
	}()
	return out
}

func filterEven(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			if n%2 != 0 {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case out <- n:
			}
		}
	}()
	return out
}

func multiplyByTen(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range in {
			select {
			case <-ctx.Done():
				return
			case out <- n * 10:
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	stage1 := source(ctx, 1, 2, 3, 4, 5, 6, 7, 8)
	stage2 := filterEven(ctx, stage1)
	stage3 := multiplyByTen(ctx, stage2)

	for val := range stage3 {
		fmt.Println("পাইপলাইন আউটপুট:", val)
	}
}
