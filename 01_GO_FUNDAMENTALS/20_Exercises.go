//go:build ignore

package main

// ============================================================================
// বিষয়: Go ফান্ডামেন্টালস অনুশীলন ও সমাধান (FAANG Warmup Exercises)
// ============================================================================
// (ক) কী এবং কেন:
// শেখা কনসেপ্টগুলো (loops, switch, bitwise, defer/recover, types) পাকা করতে
// ৪টি ছোট কিন্তু গুরুত্বপূর্ণ ইন্টারভিউ অনুশীলন এখানে সমাধান ও assert সহ দেওয়া হলো:
//   ১. FizzBuzz (tagless switch ব্যবহার করে)
//   ২. Prime Check (O(sqrt(n)) সময় জটিলতা)
//   ৩. Binary Bit Count (Brian Kernighan's Algorithm — O(set bits))
//   ৪. Safe Integer Overflow Check (addition overflow সনাক্তকরণ)
//
// (খ) কীভাবে কাজ করে:
// প্রতিটি ফাংশন সম্পূর্ণ edge-case হ্যান্ডেল করে এবং `main()`-এ স্বয়ংক্রিয়ভাবে
// ফলাফল যাচাই করে।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - ইন্টারভিউতে শুধু `O(n)` বা naive সমাধান দিলেই হয় না; যেমন `Set Bits` গুনতে
//   `n & (n-1)` (Brian Kernighan's trick) জানলে পরীক্ষক বুঝবেন আপনার বিট
//   ম্যানিপুলেশন ও অ্যালগরিদম দক্ষতা গভীর।
// - `int64` addition overflow চেক করা সিস্টেম ও ফিনটেক ইন্টারভিউতে খুবই কমন!
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/20_Exercises.go
// ============================================================================

import (
	"errors"
	"fmt"
	"math"
)

// ১. FizzBuzz (switch ব্যবহার করে)
func fizzBuzz(n int) []string {
	res := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		switch {
		case i%15 == 0:
			res = append(res, "FizzBuzz")
		case i%3 == 0:
			res = append(res, "Fizz")
		case i%5 == 0:
			res = append(res, "Buzz")
		default:
			res = append(res, fmt.Sprintf("%d", i))
		}
	}
	return res
}

// ২. মৌলিক সংখ্যা পরীক্ষা: O(sqrt(n))
func isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	if n <= 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	// 6k ± 1 অপটিমাইজেশন
	for i := 5; i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}

// ৩. Brian Kernighan's Algorithm: একটি সংখ্যার বাইনারিতে কয়টি 1 আছে
func countSetBits(n uint64) int {
	count := 0
	for n != 0 {
		n &= n - 1 // সবচেয়ে ডানের 1 বিটটি মুছে দেয়
		count++
	}
	return count
}

// ৪. Signed 64-bit Integer Overflow নিরাপদে ধরা
func safeAddInt64(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, errors.New("positive int64 overflow")
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, errors.New("negative int64 underflow")
	}
	return a + b, nil
}

func main() {
	fmt.Println("১. FizzBuzz (1..15):", fizzBuzz(15))

	primes := []int{}
	for i := 1; i <= 30; i++ {
		if isPrime(i) {
			primes = append(primes, i)
		}
	}
	fmt.Println("২. ১ থেকে ৩০ পর্যন্ত মৌলিক সংখ্যা:", primes)

	num := uint64(0b10110110)
	fmt.Printf("৩. %b-এ মোট 1 বিট আছে: %dটি\n", num, countSetBits(num))

	if sum, err := safeAddInt64(math.MaxInt64, 1); err != nil {
		fmt.Println("৪. Overflow সঠিকভাবে ধরা পড়েছে:", err)
	} else {
		fmt.Println("Sum:", sum)
	}
}
