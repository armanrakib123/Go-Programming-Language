//go:build ignore

package main

// ============================================================================
// বিষয়: context প্যাকেজ (Timeout, Deadline, Cancel, এবং Request-Scoped Values)
// ============================================================================
// (ক) কী এবং কেন:
// Google থেকে উদ্ভূত `context.Context` হলো Go-এর প্রতিটি সার্ভার ও কনকারেন্ট কাজের
// প্রাণ। এটি কল-ট্রি বরাবর cancellation signal, deadline ও request-ID বহন করে।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - `context.Context` সবসময় ফাংশনের প্রথম প্যারামিটার (`ctx context.Context`) হবে।
// - `context.WithValue`-তে কেবল request-scoped metadata (যেমন traceID) রাখুন,
//   optional function parameters বা DB connection নয়!
// - Key collision এড়াতে unexported struct/int type ব্যবহার করুন key হিসেবে।
//
// (গ) রান করার কমান্ড:
// go run 11_CONCURRENCY_AND_PARALLELISM/24_Context_Package.go
// ============================================================================

import (
	"context"
	"fmt"
	"time"
)

type ctxKey string

const traceIDKey ctxKey = "trace_id"

func slowDBQuery(ctx context.Context) (string, error) {
	traceID, _ := ctx.Value(traceIDKey).(string)
	select {
	case <-time.After(120 * time.Millisecond):
		return fmt.Sprintf("[trace=%s] query result OK", traceID), nil
	case <-ctx.Done():
		return "", fmt.Errorf("[trace=%s] query aborted: %w", traceID, ctx.Err())
	}
}

func main() {
	// ৫০ms টাইমআউট: ১২ms-এর কোয়েরি বাতিল হবে
	ctx1, cancel1 := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel1()
	ctx1 = context.WithValue(ctx1, traceIDKey, "req-001")
	if res, err := slowDBQuery(ctx1); err != nil {
		fmt.Println("কেস ১ (টাইমআউট):", err)
	} else {
		fmt.Println(res)
	}

	// ২০০ms টাইমআউট: কোয়েরি সফল হবে
	ctx2, cancel2 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel2()
	ctx2 = context.WithValue(ctx2, traceIDKey, "req-002")
	res, err := slowDBQuery(ctx2)
	fmt.Println("কেস ২ (সফল):", res, "err:", err)
}
