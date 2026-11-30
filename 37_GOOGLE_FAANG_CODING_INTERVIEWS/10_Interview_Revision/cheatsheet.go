package revision

// BinarySearchLowerBound প্রথম index রিটার্ন করে যেখানে nums[i] >= target।
func BinarySearchLowerBound(nums []int, target int) int {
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
