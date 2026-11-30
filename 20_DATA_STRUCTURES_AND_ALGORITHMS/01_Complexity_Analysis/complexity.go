// Package complexity তে Time ও Space Complexity-এর ব্যবহারিক উদাহরণ এবং
// একই সমস্যার Naive বনাম Optimized সমাধান দেখানো হয়েছে।
//
// রান করার কমান্ড: go test -v -bench=. ./20_DATA_STRUCTURES_AND_ALGORITHMS/01_Complexity_Analysis
package complexity

import "strings"

// ConstantAccess — O(1) Time, O(1) Space
// স্লাইসের দৈর্ঘ্য যাই হোক না কেন, ইনডেক্স দিয়ে সরাসরি অ্যাক্সেস করতে ধ্রুবক সময় লাগে।
func ConstantAccess(nums []int, idx int) (int, bool) {
	if idx < 0 || idx >= len(nums) {
		return 0, false
	}
	return nums[idx], true
}

// BinarySearch — O(log n) Time, O(1) Space
// প্রতি ধাপে সার্চ স্পেস অর্ধেক হয়ে যায়। ইনপুট স্লাইস অবশ্যই sorted হতে হবে।
func BinarySearch(nums []int, target int) int {
	left, right := 0, len(nums)-1
	for left <= right {
		// overflow এড়াতে (left + right)/2 এর বদলে এভাবে লেখা হয়
		mid := left + (right-left)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return -1
}

// HasPairWithSumNaive — O(n^2) Time, O(1) Space
// ব্রুট ফোর্স পদ্ধতি: প্রতিটি জোড়া (i, j) চেক করে।
func HasPairWithSumNaive(nums []int, target int) bool {
	n := len(nums)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if nums[i]+nums[j] == target {
				return true
			}
		}
	}
	return false
}

// HasPairWithSumOptimal — O(n) Time, O(n) Space
// Hash Map ব্যবহার করে Space-Time Tradeoff: আগে দেখা উপাদান ম্যাপে রাখা হয়।
func HasPairWithSumOptimal(nums []int, target int) bool {
	seen := make(map[int]struct{}, len(nums))
	for _, num := range nums {
		complement := target - num
		if _, ok := seen[complement]; ok {
			return true
		}
		seen[num] = struct{}{}
	}
	return false
}

// FibonacciNaive — O(2^n) Time, O(n) Space (recursion stack)
// ওভারল্যাপিং সাবপ্রবলেম বারবার গণনা করে, তাই এক্সপোনেনশিয়াল সময় লাগে।
func FibonacciNaive(n int) int {
	if n <= 1 {
		return n
	}
	return FibonacciNaive(n-1) + FibonacciNaive(n-2)
}

// FibonacciLinear — O(n) Time, O(1) Space
// শুধুমাত্র শেষ দুটি মান ধরে রেখে O(n) সময়ে এবং O(1) মেমোরিতে ফিবোনাচ্চি নির্ণয়।
func FibonacciLinear(n int) int {
	if n <= 1 {
		return n
	}
	prev2, prev1 := 0, 1
	for i := 2; i <= n; i++ {
		curr := prev1 + prev2
		prev2 = prev1
		prev1 = curr
	}
	return prev1
}

// BuildStringNaive — O(n^2) Time, O(n^2) Total Allocations
// Go-তে string immutable হওয়ায় লুপে '+' করলে প্রতিবার নতুন মেমোরি কপি হয়।
func BuildStringNaive(n int) string {
	res := ""
	for i := 0; i < n; i++ {
		res += "a"
	}
	return res
}

// BuildStringOptimal — O(n) Time, O(n) Space
// strings.Builder ইন্টারনাল বাফার ব্যবহার করে amortized O(1) সময়ে অ্যাপেন্ড করে।
func BuildStringOptimal(n int) string {
	var b strings.Builder
	b.Grow(n) // আগে থেকেই ক্যাপাসিটি রিজার্ভ করলে রি-অ্যালোকেশন শূন্য হয়
	for i := 0; i < n; i++ {
		b.WriteByte('a')
	}
	return b.String()
}
