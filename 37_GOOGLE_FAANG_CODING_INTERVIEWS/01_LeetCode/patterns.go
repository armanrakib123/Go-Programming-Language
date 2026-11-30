// Package leetcode-এ Blind 75 ও NeetCode 150-এর কোর অ্যালগরিদমিক প্যাটার্নগুলোর
// Idiomatic Go ইমপ্লিমেন্টেশন দেওয়া হয়েছে।
//
// রান করার কমান্ড: go test -v ./37_GOOGLE_FAANG_CODING_INTERVIEWS/01_LeetCode/...
package leetcode

import (
	"container/heap"
	"slices"
)

// ============================================================================
// প্যাটার্ন ১: Two Pointers (Sorted Array / Container With Most Water)
// ============================================================================

// TwoSumSorted হলো সাজানো (sorted) অ্যারেতে দুটি সংখ্যার যোগফল target কিনা তা বের করার O(N) সমাধান।
//
// কী এবং কেন: ব্রুট ফোর্স O(N^2)-এর বদলে দুই প্রান্ত থেকে পয়েন্টার এনে O(N) টাইম ও O(1) স্পেসে সমাধান করে।
// ইন্টারভিউ টিপ: অ্যারে sorted না থাকলে map[int]int দিয়ে O(N) স্পেসে করতে হয়।
func TwoSumSorted(nums []int, target int) []int {
	left, right := 0, len(nums)-1
	for left < right {
		sum := nums[left] + nums[right]
		if sum == target {
			// 1-indexed অথবা 0-indexed প্রশ্ন অনুযায়ী ফেরত দিতে হয়; এখানে 0-indexed।
			return []int{left, right}
		}
		if sum < target {
			left++ // যোগফল বাড়াতে বাম পয়েন্টার ডানে সরাই
		} else {
			right-- // যোগফল কমাতে ডান পয়েন্টার বামে সরাই
		}
	}
	return nil
}

// ============================================================================
// প্যাটার্ন ২: Sliding Window (Longest Substring Without Repeating Characters)
// ============================================================================

// LengthOfLongestSubstring একটি স্ট্রিংয়ে পুনরাবৃত্তিহীন সর্বোচ্চ দৈর্ঘ্যের সাবস্ট্রিং বের করে।
//
// টাইম কমপ্লেক্সিটি: O(N), কারণ প্রতিটি ক্যারেক্টার ডান ও বাম পয়েন্টার দিয়ে সর্বোচ্চ একবার ভিজিট হয়।
// স্পেস কমপ্লেক্সিটি: O(min(N, AlphabetSize))।
func LengthOfLongestSubstring(s string) int {
	lastSeen := make(map[byte]int)
	left, maxLen := 0, 0

	for right := 0; right < len(s); right++ {
		ch := s[right]
		// যদি ch আগে দেখা হয়ে থাকে এবং সেটি বর্তমান উইন্ডোর [left..right] ভেতরে থাকে:
		if idx, ok := lastSeen[ch]; ok && idx >= left {
			left = idx + 1 // উইন্ডো সরাসরি ডুপ্লিকেটের পরের ইনডেক্সে সরাই
		}
		lastSeen[ch] = right
		if cur := right - left + 1; cur > maxLen {
			maxLen = cur
		}
	}
	return maxLen
}

// ============================================================================
// প্যাটার্ন ৩: Monotonic Stack (Daily Temperatures)
// ============================================================================

// DailyTemperatures প্রতিটি দিনের জন্য পরবর্তী উষ্ণতর দিন কত দিন পরে আসবে তা বের করে।
//
// কী এবং কেন: Decreasing Monotonic Stack-এ ইনডেক্স রাখা হয়। যখনই বড় তাপমাত্রা আসে,
// স্ট্যাক থেকে ছোটগুলো পপ করে দূরত্ব (i - prevIdx) হিসাব করা হয়।
// টাইম কমপ্লেক্সিটি: O(N) — প্রতিটি ইনডেক্স একবার পুশ ও সর্বোচ্চ একবার পপ হয়।
func DailyTemperatures(temps []int) []int {
	res := make([]int, len(temps))
	stack := make([]int, 0, len(temps)) // ইনডেক্স স্টোর করবে

	for i, t := range temps {
		for len(stack) > 0 && temps[stack[len(stack)-1]] < t {
			prevIdx := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			res[prevIdx] = i - prevIdx
		}
		stack = append(stack, i)
	}
	return res
}

// ============================================================================
// প্যাটার্ন ৪: Top-K / Min-Heap (Kth Largest Element)
// ============================================================================

type intMinHeap []int

func (h intMinHeap) Len() int           { return len(h) }
func (h intMinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h intMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *intMinHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *intMinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// FindKthLargest একটি আনসর্টেড অ্যারে থেকে K-তম বৃহত্তম এলিমেন্ট বের করে।
//
// কৌশল: সাইজ K-এর একটি Min-Heap মেইনটেইন করি। হিপের মাথায় সবসময় K-তম বৃহত্তম মান থাকে।
// টাইম: O(N log K), স্পেস: O(K)। (Quickselect দিলে গড়ে O(N), তবে Worst-case O(N^2))।
func FindKthLargest(nums []int, k int) int {
	h := &intMinHeap{}
	heap.Init(h)
	for _, n := range nums {
		heap.Push(h, n)
		if h.Len() > k {
			heap.Pop(h)
		}
	}
	return (*h)[0]
}

// ============================================================================
// প্যাটার্ন ৫: Backtracking (Subsets with Copy Safety)
// ============================================================================

// Subsets একটি ইউনিক ইন্টিজার স্লাইসের সব সম্ভাব্য সাবসেট (Power Set) তৈরি করে।
//
// FAANG ইন্টারভিউ সতর্কতা: Go-তে `append(res, path)` করলে ব্যাকিং অ্যারে পরিবর্তিত হয়ে রেজাল্ট করাপ্ট হয়।
// তাই `slices.Clone(path)` বা `copy` ব্যবহার করা বাধ্যতামূলক।
func Subsets(nums []int) [][]int {
	var res [][]int
	var path []int

	var dfs func(idx int)
	dfs = func(idx int) {
		// বর্তমান পাথের নিরাপদ কপি সেভ করি
		res = append(res, slices.Clone(path))
		for i := idx; i < len(nums); i++ {
			path = append(path, nums[i]) // Choose
			dfs(i + 1)                   // Explore
			path = path[:len(path)-1]    // Unchoose (Backtrack)
		}
	}
	dfs(0)
	return res
}

// ============================================================================
// প্যাটার্ন ৬: Dynamic Programming (Coin Change — Bottom-Up Tabulation)
// ============================================================================

// CoinChange নির্দিষ্ট amount তৈরি করতে সর্বনিম্ন কতটি কয়েন লাগবে তা বের করে (সম্ভব না হলে -1)।
//
// স্টেট: dp[a] = a পরিমাণ টাকা বানাতে ন্যূনতম কয়েন সংখ্যা।
// টাইম: O(amount * len(coins)), স্পেস: O(amount)।
func CoinChange(coins []int, amount int) int {
	if amount == 0 {
		return 0
	}
	inf := amount + 1
	dp := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		dp[i] = inf
	}

	for a := 1; a <= amount; a++ {
		for _, c := range coins {
			if c <= a && dp[a-c]+1 < dp[a] {
				dp[a] = dp[a-c] + 1
			}
		}
	}

	if dp[amount] > amount {
		return -1
	}
	return dp[amount]
}
