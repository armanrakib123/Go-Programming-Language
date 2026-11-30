// Package binarysearch এ ক্লাসিক Binary Search, Lower/Upper Bound এবং Binary Search on Answer রয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/07_Binary_Search
package binarysearch

import "math"

// Search — O(log n) Time, O(1) Space
func Search(nums []int, target int) int {
	l, r := 0, len(nums)-1
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}
	return -1
}

// LowerBound — O(log n) Time, O(1) Space
// প্রথম ইনডেক্স রিটার্ন করে যেখানে nums[i] >= target (না থাকলে len(nums))।
func LowerBound(nums []int, target int) int {
	l, r := 0, len(nums)
	for l < r {
		mid := l + (r-l)/2
		if nums[mid] >= target {
			r = mid
		} else {
			l = mid + 1
		}
	}
	return l
}

// UpperBound — O(log n) Time, O(1) Space
// প্রথম ইনডেক্স রিটার্ন করে যেখানে nums[i] > target (না থাকলে len(nums))।
func UpperBound(nums []int, target int) int {
	l, r := 0, len(nums)
	for l < r {
		mid := l + (r-l)/2
		if nums[mid] > target {
			r = mid
		} else {
			l = mid + 1
		}
	}
	return l
}

// SearchRotated — O(log n) Time, O(1) Space
// ইউনিক এলিমেন্টযুক্ত রোটেটেড সর্টেড অ্যারেতে target-এর ইনডেক্স খোঁজে।
func SearchRotated(nums []int, target int) int {
	l, r := 0, len(nums)-1
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == target {
			return mid
		}
		// বাম অংশ সর্টেড কিনা পরীক্ষা করি
		if nums[l] <= nums[mid] {
			if target >= nums[l] && target < nums[mid] {
				r = mid - 1
			} else {
				l = mid + 1
			}
		} else {
			// ডান অংশ সর্টেড
			if target > nums[mid] && target <= nums[r] {
				l = mid + 1
			} else {
				r = mid - 1
			}
		}
	}
	return -1
}

// FindMinRotated — O(log n) Time, O(1) Space
// রোটেটেড সর্টেড অ্যারের সর্বনিম্ন এলিমেন্ট বের করে।
func FindMinRotated(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	l, r := 0, len(nums)-1
	for l < r {
		mid := l + (r-l)/2
		if nums[mid] > nums[r] {
			l = mid + 1
		} else {
			r = mid
		}
	}
	return nums[l], true
}

// MinEatingSpeed (Koko Eating Bananas - Binary Search on Answer)
// O(n * log(maxPile)) Time, O(1) Space
// h ঘন্টার মধ্যে সব কলা খাওয়ার জন্য সর্বনিম্ন খাওয়ার গতি k নির্ণয় করে।
func MinEatingSpeed(piles []int, h int) int {
	if len(piles) == 0 {
		return 0
	}
	maxPile := 0
	for _, p := range piles {
		if p > maxPile {
			maxPile = p
		}
	}

	canFinish := func(speed int) bool {
		hours := 0
		for _, p := range piles {
			// ceil(p / speed) ইন্টিজার দিয়ে হিসাব
			hours += (p + speed - 1) / speed
			if hours > h {
				return false
			}
		}
		return true
	}

	l, r := 1, maxPile
	for l < r {
		mid := l + (r-l)/2
		if canFinish(mid) {
			r = mid
		} else {
			l = mid + 1
		}
	}
	return l
}

// FindMedianSortedArrays — O(log(min(m, n))) Time, O(1) Space
// দুটি সর্টেড অ্যারের মিডিয়ান পার্টিশনিং টেকনিক ব্যবহার করে নির্ণয় করে।
func FindMedianSortedArrays(nums1, nums2 []int) float64 {
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}
	m, n := len(nums1), len(nums2)
	if m == 0 && n == 0 {
		return 0
	}

	totalLeft := (m + n + 1) / 2
	l, r := 0, m
	for l <= r {
		i := l + (r-l)/2
		j := totalLeft - i

		left1 := math.MinInt64
		if i > 0 {
			left1 = nums1[i-1]
		}
		right1 := math.MaxInt64
		if i < m {
			right1 = nums1[i]
		}

		left2 := math.MinInt64
		if j > 0 {
			left2 = nums2[j-1]
		}
		right2 := math.MaxInt64
		if j < n {
			right2 = nums2[j]
		}

		if left1 <= right2 && left2 <= right1 {
			maxLeft := left1
			if left2 > maxLeft {
				maxLeft = left2
			}
			if (m+n)%2 == 1 {
				return float64(maxLeft)
			}
			minRight := right1
			if right2 < minRight {
				minRight = right2
			}
			return float64(maxLeft+minRight) / 2.0
		} else if left1 > right2 {
			r = i - 1
		} else {
			l = i + 1
		}
	}
	return 0
}
