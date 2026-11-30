//go:build ignore

package main

// ============================================================================
// বিষয়: Arrays, Slices & Strings অনুশীলনী (In-Place Deduplication & Anagram)
// ============================================================================
// (ক) সমস্যা:
//   ১. সর্টেড স্লাইস থেকে O(1) অতিরিক্ত মেমরিতে ডুপ্লিকেট বাদ দিন।
//   ২. দুটি Unicode স্ট্রিং একে অপরের Anagram কিনা যাচাই করুন।
//
// (গ) রান করার কমান্ড:
// go run 03_ARRAYS_SLICES_AND_STRINGS/20_Exercises.go
// ============================================================================

import "fmt"

func removeDuplicatesSorted(nums []int) []int {
	if len(nums) == 0 {
		return nums
	}
	write := 1
	for read := 1; read < len(nums); read++ {
		if nums[read] != nums[write-1] {
			nums[write] = nums[read]
			write++
		}
	}
	return nums[:write]
}

func isAnagram(a, b string) bool {
	ra, rb := []rune(a), []rune(b)
	if len(ra) != len(rb) {
		return false
	}
	freq := make(map[rune]int, len(ra))
	for _, ch := range ra {
		freq[ch]++
	}
	for _, ch := range rb {
		freq[ch]--
		if freq[ch] < 0 {
			return false
		}
	}
	return true
}

func main() {
	nums := []int{1, 1, 2, 2, 2, 3, 4, 4, 5}
	fmt.Println("Deduplicated:", removeDuplicatesSorted(nums))
	fmt.Println("Anagram ('listen','silent'):", isAnagram("listen", "silent"))
	fmt.Println("Anagram ('বাংলা','লাবাং'):", isAnagram("বাংলা", "লাবাং"))
}
