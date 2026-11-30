//go:build ignore

package main

// ============================================================================
// বিষয়: ইনপুট ও আউটপুট (I/O with `bufio.Scanner`, `io.Reader` & `os.Stdin`)
// ============================================================================
// (ক) কী এবং কেন:
// প্রোডাকশন CLI টুল, Competitive Programming (Codeforces/AtCoder) বা
// লগ-পার্সারে দ্রুত ও মেমরি-সাশ্রয়ী I/O অপরিহার্য। `fmt.Scan` ধীর এবং বড়
// ইনপুটে (10^5+ লাইন) TLE (Time Limit Exceeded) দিতে পারে; তাই Go-তে
// সবসময় `bufio.Scanner` বা `bufio.Reader` + `bufio.Writer` ব্যবহৃত হয়।
//
// (খ) কীভাবে কাজ করে:
// যেহেতু `os.Stdin` দিলে স্ক্রিপ্ট ইনপুটের জন্য থেমে (hang) থাকে, তাই আমরা এখানে
// Go-এর শক্তিশালী `io.Reader` ইন্টারফেস ব্যবহার করে `strings.NewReader` দিয়ে
// ইনপুট স্ট্রিম সিমুলেট করছি — বাস্তবে শুধু `os.Stdin` বসালেই হুবহু একই কোড
// কীবোর্ড/পাইপ ইনপুটে কাজ করবে!
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - **bufio.Scanner Buffer Limit:** ডিফল্টভাবে `bufio.Scanner`-এর সর্বোচ্চ টোকেন
//   সাইজ মাত্র 64KB! যদি কখনো বড় লাইন পড়তে হয় (যেমন বড় JSON লগ বা CP ইনপুট),
//   অবশ্যই `scanner.Buffer(make([]byte, 64*1024), 1024*1024)` দিয়ে সীমা বাড়ান।
// - CP-তে আউটপুট দ্রুত করতে `out := bufio.NewWriter(os.Stdout)` এবং শেষে
//   `defer out.Flush()` ব্যবহার করুন।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/18_Input_Output.go
// ============================================================================

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// processStream যেকোনো io.Reader (os.Stdin, ফাইল, বা মেমরি বাফার) থেকে ডেটা পড়ে
func processStream(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	// প্রয়োজনে বড় লাইনের জন্য বাফার লিমিট বাড়ানো (এখানে 1MB)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	// Buffered Writer — দ্রুত আউটপুটের জন্য
	bw := bufio.NewWriter(w)
	defer bw.Flush()

	lineNum := 0
	total := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if lineNum == 1 {
			fmt.Fprintf(bw, "স্বাগতম, %s!\n", line)
			continue
		}
		// স্পেস দিয়ে আলাদা করা সংখ্যা যোগ করা
		for _, field := range strings.Fields(line) {
			num, err := strconv.Atoi(field)
			if err != nil {
				return fmt.Errorf("লাইন %d-এ অবৈধ সংখ্যা %q: %w", lineNum, field, err)
			}
			total += num
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("স্ক্যানার ত্রুটি: %w", err)
	}

	fmt.Fprintf(bw, "সব সংখ্যার মোট যোগফল: %d\n", total)
	return nil
}

func main() {
	// সিমুলেটেড ইনপুট (বাস্তবে কীবোর্ড থেকে পড়তে `os.Stdin` পাস করবেন)
	simulatedInput := "আরিফ\n10 20 30\n40 50\n"
	reader := strings.NewReader(simulatedInput)

	fmt.Println("=== Buffered I/O ডেমো (Non-Interactive) ===")
	if err := processStream(reader, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ত্রুটি:", err)
	}

	fmt.Println("\nটিপ: আসল stdin থেকে পড়তে লিখুন: `processStream(os.Stdin, os.Stdout)`")
}
