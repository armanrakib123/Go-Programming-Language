//go:build ignore

package main

// ============================================================================
// বিষয়: Goroutine Leaks (কেন গোরুটিন লিক হয় এবং কীভাবে ঠেকাবেন)
// ============================================================================
// (ক) কী এবং কেন:
// Garbage Collector কোনো blocked goroutine বা তার রেফারেন্স করা মেমরি পরিষ্কার করে না!
// লিক হওয়ার প্রধান কারণ: Unbuffered চ্যানেলে sender পাঠাতে চাইছে কিন্তু receiver
// টাইমআউট খেয়ে চলে গেছে। সমাধান: কমপক্ষে ১ সাইজের buffered channel (`make(chan T, 1)`)
// অথবা `select { case ch <- val: case <-ctx.Done(): }` ব্যবহার করা।
//
// (গ) রান করার কমান্ড:
// go run 11_CONCURRENCY_AND_PARALLELISM/27_Goroutine_Leaks.go
// ============================================================================

import (
	"context"
	"fmt"
	"runtime"
	"time"
)

// লিক হওয়া সংস্করণ (উদাহরণ): receiver চলে গেলে goroutine আজীবন ব্লক হয়ে থাকে
func leakySearch() {
	ch := make(chan string) // Unbuffered!
	go func() {
		time.Sleep(60 * time.Millisecond)
		ch <- "ফলাফল" // কেউ রিসিভ না করলে চিরতরে আটকে যাবে
	}()
	select {
	case <-ch:
	case <-time.After(10 * time.Millisecond):
		// টাইমআউট হয়ে ফাংশন ফিরে এল, কিন্তু উপরের goroutine লিক হলো!
	}
}

// লিক-মুক্ত সংস্করণ: buffered channel অথবা ctx.Done() ব্যবহার
func safeSearch(ctx context.Context) string {
	ch := make(chan string, 1) // Capacity 1 থাকায় receiver চলে গেলেও sender ব্লক হয় না
	go func() {
		time.Sleep(60 * time.Millisecond)
		select {
		case ch <- "নিরাপদ ফলাফল":
		case <-ctx.Done():
		}
	}()

	select {
	case res := <-ch:
		return res
	case <-time.After(10 * time.Millisecond):
		return "টাইমআউট (কিন্তু কোনো গোরুটিন লিক হবে না)"
	}
}

func main() {
	before := runtime.NumGoroutine()
	leakySearch()
	time.Sleep(80 * time.Millisecond)
	afterLeak := runtime.NumGoroutine()
	fmt.Printf("Before=%d, After leakySearch=%d (১টি গোরুটিন লিক হয়েছে!)\n", before, afterLeak)

	ctx, cancel := context.WithCancel(context.Background())
	fmt.Println(safeSearch(ctx))
	cancel()
	time.Sleep(80 * time.Millisecond)
	fmt.Printf("After safeSearch=%d (আর কোনো লিক নেই!)\n", runtime.NumGoroutine())
}
