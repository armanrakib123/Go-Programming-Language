// Package stringsalgo তে স্ট্রিং ও প্যাটার্ন ম্যাচিং অ্যালগরিদমসমূহ দেওয়া হয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/03_Strings
package stringsalgo

import (
	"fmt"
	"strings"
)

// KMPSearch — O(n + m) Time, O(m) Space
// Knuth-Morris-Pratt অ্যালগরিদম: টেক্সটে প্যাটার্নের সব occurrence-এর ইনডেক্স রিটার্ন করে।
func KMPSearch(text, pattern string) []int {
	if len(pattern) == 0 {
		return nil
	}
	if len(text) < len(pattern) {
		return nil
	}

	// ১. LPS (Longest Proper Prefix which is also Suffix) টেবিল তৈরি
	lps := buildLPS(pattern)
	var matches []int

	i, j := 0, 0 // i -> text, j -> pattern
	for i < len(text) {
		if text[i] == pattern[j] {
			i++
			j++
			if j == len(pattern) {
				matches = append(matches, i-j)
				j = lps[j-1] // ওভারল্যাপিং ম্যাচ খুঁজতে LPS অনুযায়ী পেছনে যাই
			}
		} else if j > 0 {
			j = lps[j-1]
		} else {
			i++
		}
	}
	return matches
}

func buildLPS(pattern string) []int {
	lps := make([]int, len(pattern))
	length := 0
	for i := 1; i < len(pattern); {
		if pattern[i] == pattern[length] {
			length++
			lps[i] = length
			i++
		} else if length > 0 {
			length = lps[length-1]
		} else {
			lps[i] = 0
			i++
		}
	}
	return lps
}

// RabinKarpSearch — O(n + m) Average Time, O(n*m) Worst Case, O(1) Space
// Rolling Hash ব্যবহার করে প্যাটার্ন খোঁজে।
func RabinKarpSearch(text, pattern string) []int {
	n, m := len(text), len(pattern)
	if m == 0 || n < m {
		return nil
	}

	const base = 256
	const mod = 1000000007

	var pHash, tHash int64
	var h int64 = 1
	// h = pow(base, m-1) % mod
	for i := 0; i < m-1; i++ {
		h = (h * base) % mod
	}

	for i := 0; i < m; i++ {
		pHash = (pHash*base + int64(pattern[i])) % mod
		tHash = (tHash*base + int64(text[i])) % mod
	}

	var matches []int
	for i := 0; i <= n-m; i++ {
		if pHash == tHash {
			// Hash collision এড়াতে সরাসরি সাবস্ট্রিং তুলনা করা বাধ্যতামূলক
			if text[i:i+m] == pattern {
				matches = append(matches, i)
			}
		}
		if i < n-m {
			tHash = (base*(tHash-int64(text[i])*h) + int64(text[i+m])) % mod
			if tHash < 0 {
				tHash += mod
			}
		}
	}
	return matches
}

// LongestPalindromicSubstring — O(n^2) Time, O(1) Space
// প্রতিটি ইনডেক্সকে কেন্দ্র ধরে (odd ও even দৈর্ঘ্যের জন্য) দুই দিকে প্রসারিত হয়।
func LongestPalindromicSubstring(s string) string {
	if len(s) < 2 {
		return s
	}
	start, maxLen := 0, 1
	expand := func(l, r int) {
		for l >= 0 && r < len(s) && s[l] == s[r] {
			if r-l+1 > maxLen {
				start = l
				maxLen = r - l + 1
			}
			l--
			r++
		}
	}

	for i := 0; i < len(s); i++ {
		expand(i, i)   // Odd length palindrome (যেমন "aba")
		expand(i, i+1) // Even length palindrome (যেমন "abba")
	}
	return s[start : start+maxLen]
}

// GroupAnagrams — O(n * k) Time, O(n * k) Space (k = গড় স্ট্রিং দৈর্ঘ্য)
// Go-তে [26]int একটি comparable array, তাই সর্ট না করেই সরাসরি map key হিসেবে ব্যবহার করা যায়!
func GroupAnagrams(strs []string) [][]string {
	groups := make(map[[26]int][]string)
	for _, s := range strs {
		var freq [26]int
		for i := 0; i < len(s); i++ {
			if s[i] >= 'a' && s[i] <= 'z' {
				freq[s[i]-'a']++
			}
		}
		groups[freq] = append(groups[freq], s)
	}
	res := make([][]string, 0, len(groups))
	for _, grp := range groups {
		res = append(res, grp)
	}
	return res
}

// LongestCommonPrefix — O(S) Time (S = সব স্ট্রিংয়ের মোট অক্ষর), O(1) Space
func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	prefix := strs[0]
	for i := 1; i < len(strs); i++ {
		for !strings.HasPrefix(strs[i], prefix) {
			if len(prefix) == 0 {
				return ""
			}
			prefix = prefix[:len(prefix)-1]
		}
	}
	return prefix
}

// CompressString — O(n) Time, O(n) Space
// Run-Length Encoding: "aabcccccaaa" -> "a2b1c5a3" (যদি ছোট না হয় তবে মূল স্ট্রিং দেয়)
func CompressString(s string) string {
	if len(s) <= 2 {
		return s
	}
	var b strings.Builder
	count := 1
	for i := 1; i <= len(s); i++ {
		if i < len(s) && s[i] == s[i-1] {
			count++
		} else {
			b.WriteByte(s[i-1])
			b.WriteString(fmt.Sprintf("%d", count))
			count = 1
		}
	}
	if b.Len() >= len(s) {
		return s
	}
	return b.String()
}
