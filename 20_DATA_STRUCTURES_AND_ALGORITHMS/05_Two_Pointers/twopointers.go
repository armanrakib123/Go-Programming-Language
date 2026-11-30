// Package twopointers এ Two Pointers প্যাটার্নের ক্লাসিক FAANG সমস্যাসমূহ সমাধান করা হয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/05_Two_Pointers
package twopointers

import (
	"sort"
	"unicode"
)

// TwoSumSorted — O(n) Time, O(1) Space
// সর্টেড অ্যারেতে দুটি সংখ্যার যোগফল target হলে 0-based ইনডেক্স দেয়।
func TwoSumSorted(nums []int, target int) (int, int, bool) {
	l, r := 0, len(nums)-1
	for l < r {
		sum := nums[l] + nums[r]
		if sum == target {
			return l, r, true
		}
		if sum < target {
			l++
		} else {
			r--
		}
	}
	return -1, -1, false
}

// ThreeSum — O(n^2) Time, O(1) Auxiliary Space (সর্টিংয়ের স্পেস বাদে)
// তিনটি সংখ্যার যোগফল 0 হয় এমন সব অনন্য ট্রিপলেট রিটার্ন করে।
func ThreeSum(nums []int) [][]int {
	sort.Ints(nums)
	var res [][]int
	n := len(nums)

	for i := 0; i < n-2; i++ {
		// যেহেতু সর্টেড, প্রথম সংখ্যা পজিটিভ হলে পরেরগুলো মিলে কখনো ০ হবে না
		if nums[i] > 0 {
			break
		}
		if i > 0 && nums[i] == nums[i-1] {
			continue // ডুপ্লিকেট এড়াই
		}
		l, r := i+1, n-1
		for l < r {
			sum := nums[i] + nums[l] + nums[r]
			if sum == 0 {
				res = append(res, []int{nums[i], nums[l], nums[r]})
				l++
				r--
				for l < r && nums[l] == nums[l-1] {
					l++
				}
				for l < r && nums[r] == nums[r+1] {
					r--
				}
			} else if sum < 0 {
				l++
			} else {
				r--
			}
		}
	}
	return res
}

// MaxArea (Container With Most Water) — O(n) Time, O(1) Space
// দুটি দেয়ালের মধ্যে সর্বোচ্চ কত পানি রাখা যাবে তা বের করে।
func MaxArea(heights []int) int {
	l, r := 0, len(heights)-1
	best := 0
	for l < r {
		h := heights[l]
		if heights[r] < h {
			h = heights[r]
		}
		area := h * (r - l)
		if area > best {
			best = area
		}
		// প্রস্থ কমছে, তাই বড় উচ্চতা পাওয়ার আশায় ছোট দেয়ালটি সরাই
		if heights[l] < heights[r] {
			l++
		} else {
			r--
		}
	}
	return best
}

// TrapRainWater — O(n) Time, O(1) Space
// দুই দিক থেকে leftMax ও rightMax মেইনটেইন করে জমে থাকা বৃষ্টির পানি গণনা করে।
func TrapRainWater(height []int) int {
	if len(height) < 3 {
		return 0
	}
	l, r := 0, len(height)-1
	leftMax, rightMax := 0, 0
	water := 0
	for l < r {
		if height[l] < height[r] {
			if height[l] >= leftMax {
				leftMax = height[l]
			} else {
				water += leftMax - height[l]
			}
			l++
		} else {
			if height[r] >= rightMax {
				rightMax = height[r]
			} else {
				water += rightMax - height[r]
			}
			r--
		}
	}
	return water
}

// RemoveDuplicates — O(n) Time, O(1) Space
// সর্টেড স্লাইস থেকে ইন-প্লেস ডুপ্লিকেট সরিয়ে নতুন দৈর্ঘ্য রিটার্ন করে।
func RemoveDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	slow := 1
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] != nums[fast-1] {
			nums[slow] = nums[fast]
			slow++
		}
	}
	return slow
}

// IsValidPalindrome — O(n) Time, O(n) Space (Unicode-safe rune slice)
// শুধু বর্ণ ও সংখ্যা বিবেচনা করে কেস-ইনসেন্সিটিভ প্যালিনড্রোম চেক করে।
func IsValidPalindrome(s string) bool {
	runes := []rune(s)
	l, r := 0, len(runes)-1
	for l < r {
		for l < r && !isAlphaNum(runes[l]) {
			l++
		}
		for l < r && !isAlphaNum(runes[r]) {
			r--
		}
		if unicode.ToLower(runes[l]) != unicode.ToLower(runes[r]) {
			return false
		}
		l++
		r--
	}
	return true
}

func isAlphaNum(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
