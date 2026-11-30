// Package appletagged-এ Apple ইন্টারভিউয়ের ৪টি গুরুত্বপূর্ণ প্রবলেমের
// প্রোডাকশন-মানের Go সমাধান ও কনকারেন্ট/মেমোরি অপ্টিমাইজেশন দেখানো হয়েছে।
//
// রান করার কমান্ড: go test -v -race ./37_GOOGLE_FAANG_CODING_INTERVIEWS/06_Apple_Tagged_Problems/...
package appletagged

import "sync"

// ============================================================================
// ১. Group Anagrams (O(N * K) using [26]byte Frequency Key)
// ============================================================================
// Go টিপ: স্ট্রিং সর্ট না করে `[26]byte` অ্যারে ম্যাপের কী (comparable) হিসেবে ব্যবহার করলে
// প্রতিটি শব্দে সর্টিংয়ের O(K log K) সময় বেঁচে O(K) হয়!

func GroupAnagrams(strs []string) [][]string {
	groups := make(map[[26]byte][]string)
	for _, s := range strs {
		var key [26]byte
		for i := 0; i < len(s); i++ {
			key[s[i]-'a']++
		}
		groups[key] = append(groups[key], s)
	}

	res := make([][]string, 0, len(groups))
	for _, grp := range groups {
		res = append(res, grp)
	}
	return res
}

// ============================================================================
// ২. Product of Array Except Self (O(N) Time, O(1) Extra Space)
// ============================================================================
// ডিভিশন অপারেটর ছাড়াই:
// পাস ১ (বাম থেকে ডান): res[i] = i-এর বামের সব সংখ্যার গুণফল।
// পাস ২ (ডান থেকে বাম): suffix গুণফল মেইনটেইন করে res[i] *= suffix।

func ProductExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)

	prefix := 1
	for i := 0; i < n; i++ {
		res[i] = prefix
		prefix *= nums[i]
	}

	suffix := 1
	for i := n - 1; i >= 0; i-- {
		res[i] *= suffix
		suffix *= nums[i]
	}
	return res
}

// ============================================================================
// ৩. Word Break (DP + Dictionary Set)
// ============================================================================
// dp[i] = true যদি s[:i] ডিকশনারির শব্দ দিয়ে তৈরি করা যায়।
// টাইম: O(N^2 * avgWordLen) অথবা maxWordLen দিয়ে প্রুন করলে O(N * maxLen)।

func WordBreak(s string, wordDict []string) bool {
	dict := make(map[string]bool, len(wordDict))
	maxLen := 0
	for _, w := range wordDict {
		dict[w] = true
		if len(w) > maxLen {
			maxLen = len(w)
		}
	}

	dp := make([]bool, len(s)+1)
	dp[0] = true

	for i := 1; i <= len(s); i++ {
		for l := 1; l <= maxLen && l <= i; l++ {
			if dp[i-l] && dict[s[i-l:i]] {
				dp[i] = true
				break
			}
		}
	}
	return dp[len(s)]
}

// ============================================================================
// ৪. Design Hit Counter (Thread-Safe Circular Ring Buffer — O(1) Space!)
// ============================================================================
// অ্যাপল ফলো-আপ: প্রতি সেকেন্ডে হাজার হাজার হিট এলে কিউ (queue) অনেক বড় হয়ে যাবে।
// ৩০০ সাইজের Fixed Circular Buffer (`times[300]`, `hits[300]`) ব্যবহার করলে
// Hit() O(1) টাইম ও মেমোরি সবসময় O(300) = O(1) থাকে! কনকারেন্সির জন্য Mutex যুক্ত করা হয়েছে।

type HitCounter struct {
	mu    sync.Mutex
	times [300]int
	hits  [300]int
}

func NewHitCounter() *HitCounter {
	return &HitCounter{}
}

func (hc *HitCounter) Hit(timestamp int) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	idx := timestamp % 300
	if hc.times[idx] != timestamp {
		// পুরনো ৩০০ সেকেন্ড আগের বাকেট রিসেট করি
		hc.times[idx] = timestamp
		hc.hits[idx] = 1
	} else {
		hc.hits[idx]++
	}
}

func (hc *HitCounter) GetHits(timestamp int) int {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	total := 0
	for i := 0; i < 300; i++ {
		if timestamp-hc.times[i] < 300 && hc.times[i] > 0 {
			total += hc.hits[i]
		}
	}
	return total
}
