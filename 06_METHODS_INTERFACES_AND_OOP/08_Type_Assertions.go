//go:build ignore

// ============================================================================
// বিষয়: টাইপ অ্যাসারশন (Type Assertions: `x.(T)` এবং `comma-ok` ইডিওম)
// ============================================================================
// (a) কী এবং কেন:
//     যখন একটি ভ্যারিয়েবলের স্ট্যাটিক টাইপ হলো কোনো ইন্টারফেস (যেমন `any` বা `io.Reader`),
//     তখন তার ভেতরের আসল Concrete Type বা আরও নির্দিষ্ট একটি ইন্টারফেস বের করে আনার
//     জন্য **Type Assertion** (`val, ok := x.(T)`) ব্যবহৃত হয়।
//
// (b) সেফটি নিয়ম (FAANG ইন্টারভিউ টিপ):
//     - `v := x.(T)` (Single-value assertion): যদি টাইপ না মিলে তবে **panic** করে!
//     - `v, ok := x.(T)` (Comma-ok idiom): কখনোই panic করে না; না মিললে `ok = false`
//       এবং `v` হয় `T`-এর zero value। প্রোডাকশনে সবসময় `comma-ok` ব্যবহার করুন!
//
// (c) বোনাস প্যাটার্ন:
//     Standard Library-এর `io.Copy` পারফরম্যান্স বাড়াতে Type Assertion দিয়ে চেক করে
//     ইন্টারফেসটি গোপনে `io.WriterTo` বা `io.ReaderFrom` ইমপ্লিমেন্ট করেছে কিনা!
//
// রান করার কমান্ড: go run 06_METHODS_INTERFACES_AND_OOP/08_Type_Assertions.go
// ============================================================================

package main

import (
	"bytes"
	"fmt"
	"io"
)

// optionalFlush একটি প্রোডাকশন প্যাটার্ন — অপশনাল ক্যাপাবিলিটি চেক করা।
func writeAndMaybeFlush(w io.Writer, data string) {
	_, _ = w.Write([]byte(data))

	// চেক করছি এই Writer-টির ভেতরে `Flush() error` সক্ষমতা আছে কিনা!
	if flusher, ok := w.(interface{ Flush() error }); ok {
		fmt.Println("Flush ক্যাপাবিলিটি পাওয়া গেছে, Flush করা হচ্ছে...")
		_ = flusher.Flush()
	} else {
		fmt.Println("এই Writer-এ Flush ক্যাপাবিলিটি নেই (সাধারণ Write সম্পন্ন)।")
	}
}

type FlushableBuffer struct {
	bytes.Buffer
}

func (f *FlushableBuffer) Flush() error {
	fmt.Println("-> FlushableBuffer ফ্লাশ সম্পন্ন!")
	return nil
}

func main() {
	var x any = "Hello Go Engineers"

	// ১. নিরাপদ Type Assertion (Comma-ok)
	if s, ok := x.(string); ok {
		fmt.Println("স্ট্রিং পাওয়া গেছে:", s)
	}

	if num, ok := x.(int); ok {
		fmt.Println("সংখ্যা:", num)
	} else {
		fmt.Printf("x কোনো int নয় (zero value=%d, ok=%v)\n", num, ok)
	}

	// ২. ইন্টারফেস থেকে অন্য ইন্টারফেসে Assertion (Optional behavior upgrade)
	var plainBuf bytes.Buffer
	writeAndMaybeFlush(&plainBuf, "ping")

	var flushBuf FlushableBuffer
	writeAndMaybeFlush(&flushBuf, "pong")
}
