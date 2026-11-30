// Package arrays এ ক্লাসিক Array ও Slice অ্যালগরিদমসমূহ ইমপ্লিমেন্ট করা হয়েছে।
//
// রান করার কমান্ড: go test -v ./20_DATA_STRUCTURES_AND_ALGORITHMS/02_Arrays
package arrays

// MaxSubarraySum (Kadane's Algorithm) — O(n) Time, O(1) Space
// একটি অ্যারের সবচেয়ে বড় যোগফলের কন্টিনিউয়াস সাবঅ্যারে খুঁজে বের করে।
// লক্ষ্যণীয়: সব সংখ্যা নেগেটিভ হলেও সঠিক উত্তর দেয় কারণ nums[0] দিয়ে শুরু হয়।
func MaxSubarraySum(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	currSum := nums[0]
	maxSum := nums[0]
	for i := 1; i < len(nums); i++ {
		// আগের সাবঅ্যারে চালিয়ে যাওয়া ভালো নাকি nums[i] থেকে নতুন শুরু করা ভালো
		if currSum+nums[i] > nums[i] {
			currSum += nums[i]
		} else {
			currSum = nums[i]
		}
		if currSum > maxSum {
			maxSum = currSum
		}
	}
	return maxSum
}

// SortColors (Dutch National Flag Algorithm) — O(n) Time, O(1) Space
// শুধুমাত্র 0, 1, এবং 2 থাকা অ্যারে এক পাসে ইন-প্লেস সর্ট করে।
func SortColors(nums []int) {
	low, mid, high := 0, 0, len(nums)-1
	for mid <= high {
		switch nums[mid] {
		case 0:
			nums[low], nums[mid] = nums[mid], nums[low]
			low++
			mid++
		case 1:
			mid++
		case 2:
			nums[mid], nums[high] = nums[high], nums[mid]
			high--
			// এখানে mid++ করা যাবে না, কারণ high থেকে আসা নতুন মান এখনো পরীক্ষা করা হয়নি
		}
	}
}

// RotateRight — O(n) Time, O(1) Space
// Reversal Algorithm ব্যবহার করে অ্যারে ডানদিকে k ধাপ রোটেট করে।
func RotateRight(nums []int, k int) {
	n := len(nums)
	if n <= 1 {
		return
	}
	k %= n
	if k < 0 {
		k += n
	}
	if k == 0 {
		return
	}
	reverse(nums, 0, n-1)
	reverse(nums, 0, k-1)
	reverse(nums, k, n-1)
}

func reverse(nums []int, l, r int) {
	for l < r {
		nums[l], nums[r] = nums[r], nums[l]
		l++
		r--
	}
}

// ProductExceptSelf — O(n) Time, O(1) Auxiliary Space (আউটপুট স্লাইস ব্যতীত)
// ডিভিশন ছাড়াই প্রতিটি ইন্ডেক্সের জন্য বাকি সব সংখ্যার গুণফল বের করে।
func ProductExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)
	if n == 0 {
		return res
	}

	// প্রথম পাস: বাম দিকের Prefix গুণফল সংরক্ষণ
	prefix := 1
	for i := 0; i < n; i++ {
		res[i] = prefix
		prefix *= nums[i]
	}

	// দ্বিতীয় পাস: ডান দিকের Suffix গুণফল গুণ করা
	suffix := 1
	for i := n - 1; i >= 0; i-- {
		res[i] *= suffix
		suffix *= nums[i]
	}
	return res
}

// MajorityElement (Boyer-Moore Voting Algorithm) — O(n) Time, O(1) Space
// যে উপাদান n/2 বারের বেশি আছে তা খুঁজে বের করে। (নিরাপত্তার জন্য ভেরিফিকেশন পাস যুক্ত)
func MajorityElement(nums []int) (int, bool) {
	if len(nums) == 0 {
		return 0, false
	}
	candidate, count := 0, 0
	for _, num := range nums {
		if count == 0 {
			candidate = num
		}
		if num == candidate {
			count++
		} else {
			count--
		}
	}
	// নিশ্চিত করা যে ক্যান্ডিডেট সত্যিই > n/2 বার আছে
	freq := 0
	for _, num := range nums {
		if num == candidate {
			freq++
		}
	}
	return candidate, freq > len(nums)/2
}

// NextPermutation — O(n) Time, O(1) Space
// লেক্সিকোগ্রাফিক্যালি পরবর্তী বড় পারমুটেশন ইন-প্লেস তৈরি করে।
func NextPermutation(nums []int) {
	n := len(nums)
	if n <= 1 {
		return
	}
	// ১. ডান থেকে প্রথম এমন ইনডেক্স i খুঁজুন যেখানে nums[i] < nums[i+1]
	i := n - 2
	for i >= 0 && nums[i] >= nums[i+1] {
		i--
	}
	// ২. যদি এমন i পাওয়া যায়, ডান থেকে nums[i]-এর চেয়ে বড় প্রথম মানের সাথে swap করুন
	if i >= 0 {
		j := n - 1
		for nums[j] <= nums[i] {
			j--
		}
		nums[i], nums[j] = nums[j], nums[i]
	}
	// ৩. i+1 থেকে শেষ পর্যন্ত reverse করুন যাতে ন্যূনতম লেক্সিকোগ্রাফিক্যাল অংশ পাওয়া যায়
	reverse(nums, i+1, n-1)
}
