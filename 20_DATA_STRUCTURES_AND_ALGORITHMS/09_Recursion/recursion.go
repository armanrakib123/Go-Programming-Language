// Package recursion এ Recursion ও Divide-and-Conquer এর ক্লাসিক সমস্যাসমূহ রয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/09_Recursion
package recursion

import "fmt"

// FastPowMod — O(log exp) Time, O(log exp) Stack Space
// মডুলার এক্সপোনেনসিয়েশন: (base^exp) % mod নির্ণয় করে।
func FastPowMod(base, exp, mod int64) int64 {
	if mod == 1 {
		return 0
	}
	if exp == 0 {
		return 1
	}
	base %= mod
	half := FastPowMod(base, exp/2, mod)
	res := (half * half) % mod
	if exp%2 == 1 {
		res = (res * base) % mod
	}
	return res
}

// TowerOfHanoi — O(2^n) Time, O(n) Stack Space
// n-টি ডিস্ক 'from' থেকে 'to' রডে 'aux'-এর সাহায্যে সরানোর ধাপসমূহ রিটার্ন করে।
func TowerOfHanoi(n int, from, to, aux string) []string {
	var moves []string
	var solve func(disks int, src, dst, helper string)
	solve = func(disks int, src, dst, helper string) {
		if disks <= 0 {
			return
		}
		if disks == 1 {
			moves = append(moves, fmt.Sprintf("%s->%s", src, dst))
			return
		}
		solve(disks-1, src, helper, dst)
		moves = append(moves, fmt.Sprintf("%s->%s", src, dst))
		solve(disks-1, helper, dst, src)
	}
	solve(n, from, to, aux)
	return moves
}

// Subsets — O(n * 2^n) Time, O(n) Auxiliary Stack Space
// রিকার্শনের মাধ্যমে একটি সেটের সবগুলো সাবসেট (Power Set) তৈরি করে।
func Subsets(nums []int) [][]int {
	var res [][]int
	var curr []int

	var dfs func(idx int)
	dfs = func(idx int) {
		if idx == len(nums) {
			// অত্যন্ত জরুরি: স্লাইসের আলাদা কপি সংরক্ষণ করা
			cp := make([]int, len(curr))
			copy(cp, curr)
			res = append(res, cp)
			return
		}
		// ১. nums[idx] কে নিলাম না
		dfs(idx + 1)
		// ২. nums[idx] কে নিলাম
		curr = append(curr, nums[idx])
		dfs(idx + 1)
		curr = curr[:len(curr)-1]
	}

	dfs(0)
	return res
}

// Josephus — O(n) Time, O(n) Stack Space (0-indexed শেষ বেঁচে থাকা ব্যক্তি)
// n জন বৃত্তাকারে দাঁড়ালে প্রতি k-তম ব্যক্তিকে বাদ দিলে কে টিকে থাকবে।
func Josephus(n, k int) int {
	if n <= 1 {
		return 0
	}
	return (Josephus(n-1, k) + k) % n
}

// ReverseSliceRecursive — O(n^2) Time, O(n) Stack Space
// অতিরিক্ত অ্যারে লুপ ছাড়াই শুধু রিকার্শন দিয়ে স্লাইস (বা স্ট্যাক) রিভার্স করার উদাহরণ।
func ReverseSliceRecursive(s *[]int) {
	if len(*s) <= 1 {
		return
	}
	top := (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	ReverseSliceRecursive(s)
	insertAtBottom(s, top)
}

func insertAtBottom(s *[]int, val int) {
	if len(*s) == 0 {
		*s = append(*s, val)
		return
	}
	top := (*s)[len(*s)-1]
	*s = (*s)[:len(*s)-1]
	insertAtBottom(s, val)
	*s = append(*s, top)
}
