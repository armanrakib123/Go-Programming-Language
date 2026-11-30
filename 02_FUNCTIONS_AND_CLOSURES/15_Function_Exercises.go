//go:build ignore

package main

// ============================================================================
// বিষয়: Function Exercises (Memoizer, Retry Wrapper ও Pipeline Composer)
// ============================================================================
// (ক) FAANG-স্টাইল অনুশীলনী:
//   ১. জেনেরিক-ধাঁচের Memoize ফাংশন (একটি ব্যয়বহুল ফাংশনের রেজাল্ট ক্যাশ করা)
//   ২. Functional Retry Wrapper (অস্থায়ী ব্যর্থতায় নির্দিষ্ট সংখ্যক বার চেষ্টা)
//   ৩. Function Composition (`compose(f, g)(x) = f(g(x))`)
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/15_Function_Exercises.go
// ============================================================================

import (
	"errors"
	"fmt"
)

func memoize(fn func(int) int) func(int) int {
	cache := make(map[int]int)
	return func(n int) int {
		if v, ok := cache[n]; ok {
			return v
		}
		res := fn(n)
		cache[n] = res
		return res
	}
}

func retry(attempts int, fn func() error) error {
	var err error
	for i := 1; i <= attempts; i++ {
		if err = fn(); err == nil {
			return nil
		}
		fmt.Printf("চেষ্টা #%d ব্যর্থ: %v\n", i, err)
	}
	return err
}

func compose(f, g func(int) int) func(int) int {
	return func(x int) int {
		return f(g(x))
	}
}

func main() {
	// ১. Memoization পরীক্ষা
	calls := 0
	slowSquare := memoize(func(x int) int {
		calls++
		return x * x
	})
	fmt.Println(slowSquare(9), slowSquare(9), "মোট আসল কল:", calls)

	// ২. Retry পরীক্ষা
	tryCount := 0
	err := retry(3, func() error {
		tryCount++
		if tryCount < 3 {
			return errors.New("নেটওয়ার্ক টাইমআউট")
		}
		return nil
	})
	fmt.Println("Retry চূড়ান্ত এরর:", err)

	// ৩. Function Composition
	addOne := func(x int) int { return x + 1 }
	double := func(x int) int { return x * 2 }
	h := compose(double, addOne) // (x + 1) * 2
	fmt.Println("compose(double, addOne)(5) =", h(5))
}
