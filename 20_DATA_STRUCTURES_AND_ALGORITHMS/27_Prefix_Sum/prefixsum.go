package prefixsum

// SubarraySum — O(n) Time, O(n) Space
func SubarraySum(nums []int, k int) int {
	freq := map[int]int{0: 1}
	sum, count := 0, 0
	for _, x := range nums {
		sum += x
		count += freq[sum-k]
		freq[sum]++
	}
	return count
}
