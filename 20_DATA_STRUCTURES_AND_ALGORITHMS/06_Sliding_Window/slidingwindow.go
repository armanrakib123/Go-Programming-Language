// Package slidingwindow তে Fixed এবং Variable Sliding Window প্যাটার্নের সমাধান রয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/06_Sliding_Window
package slidingwindow

// MaxSumSubarrayK — O(n) Time, O(1) Space
// Fixed Window: k দৈর্ঘ্যের কন্টিনিউয়াস সাবঅ্যারের সর্বোচ্চ যোগফল নির্ণয় করে।
func MaxSumSubarrayK(nums []int, k int) (int, bool) {
	if k <= 0 || k > len(nums) {
		return 0, false
	}
	windowSum := 0
	for i := 0; i < k; i++ {
		windowSum += nums[i]
	}
	best := windowSum
	for i := k; i < len(nums); i++ {
		windowSum += nums[i] - nums[i-k]
		if windowSum > best {
			best = windowSum
		}
	}
	return best, true
}

// LengthOfLongestSubstring — O(n) Time, O(1) Space (256 ASCII array)
// পুনরাবৃত্তি ছাড়া সবচেয়ে দীর্ঘ সাবস্ট্রিংয়ের দৈর্ঘ্য রিটার্ন করে।
func LengthOfLongestSubstring(s string) int {
	var lastSeen [256]int
	for i := range lastSeen {
		lastSeen[i] = -1
	}

	left, best := 0, 0
	for right := 0; right < len(s); right++ {
		ch := s[right]
		if lastSeen[ch] >= left {
			// সরাসরি ডুপ্লিকেটের পরের ইনডেক্সে জাম্প করি (O(1) shrink)
			left = lastSeen[ch] + 1
		}
		lastSeen[ch] = right
		if right-left+1 > best {
			best = right - left + 1
		}
	}
	return best
}

// MinWindowSubstring — O(|s| + |t|) Time, O(1) Space
// s-এর মধ্যে সবচেয়ে ছোট সাবস্ট্রিং খোঁজে যাতে t-এর সব ক্যারেক্টার (ফ্রিকোয়েন্সিসহ) থাকে।
func MinWindowSubstring(s, t string) string {
	if len(t) == 0 || len(s) < len(t) {
		return ""
	}
	var need [256]int
	required := 0
	for i := 0; i < len(t); i++ {
		if need[t[i]] == 0 {
			required++
		}
		need[t[i]]++
	}

	var have [256]int
	formed := 0
	left := 0
	bestLen, bestStart := len(s)+1, 0

	for right := 0; right < len(s); right++ {
		c := s[right]
		have[c]++
		if need[c] > 0 && have[c] == need[c] {
			formed++
		}

		// সব ক্যারেক্টার পাওয়া গেলে বাম দিক থেকে যত সম্ভব ছোট করার চেষ্টা করি
		for formed == required {
			if right-left+1 < bestLen {
				bestLen = right - left + 1
				bestStart = left
			}
			lc := s[left]
			have[lc]--
			if need[lc] > 0 && have[lc] < need[lc] {
				formed--
			}
			left++
		}
	}

	if bestLen > len(s) {
		return ""
	}
	return s[bestStart : bestStart+bestLen]
}

// CharacterReplacement — O(n) Time, O(1) Space
// সর্বোচ্চ k-টি অক্ষর পরিবর্তন করে একই অক্ষরের সবচেয়ে লম্বা সাবস্ট্রিং।
func CharacterReplacement(s string, k int) int {
	var freq [26]int
	left, maxFreq, best := 0, 0, 0
	for right := 0; right < len(s); right++ {
		idx := s[right] - 'A'
		freq[idx]++
		if freq[idx] > maxFreq {
			maxFreq = freq[idx]
		}
		// উইন্ডোর দৈর্ঘ্য - সর্বোচ্চ ফ্রিকোয়েন্সি > k হলে উইন্ডো অবৈধ
		for (right-left+1)-maxFreq > k {
			freq[s[left]-'A']--
			left++
		}
		if right-left+1 > best {
			best = right - left + 1
		}
	}
	return best
}

// MaxSlidingWindow — O(n) Time, O(k) Space
// Monotonic Decreasing Deque (ইনডেক্স সংরক্ষণ করে) ব্যবহার করে প্রতিটি k-সাইজ উইন্ডোর সর্বোচ্চ মান বের করে।
func MaxSlidingWindow(nums []int, k int) []int {
	if k <= 0 || len(nums) == 0 {
		return nil
	}
	if k > len(nums) {
		k = len(nums)
	}
	deque := make([]int, 0, k)
	res := make([]int, 0, len(nums)-k+1)

	for i := 0; i < len(nums); i++ {
		// উইন্ডোর বাইরে চলে যাওয়া পুরোনো ইনডেক্স সামনে থেকে বাদ দিই
		if len(deque) > 0 && deque[0] <= i-k {
			deque = deque[1:]
		}
		// নতুন মানের চেয়ে ছোট মানগুলো পেছন থেকে পপ করি (কারণ এরা আর কখনো ম্যাক্স হবে না)
		for len(deque) > 0 && nums[deque[len(deque)-1]] <= nums[i] {
			deque = deque[:len(deque)-1]
		}
		deque = append(deque, i)
		if i >= k-1 {
			res = append(res, nums[deque[0]])
		}
	}
	return res
}
