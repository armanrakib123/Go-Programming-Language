package bitmanip

func SingleNumber(nums []int) int {
	ans := 0
	for _, n := range nums {
		ans ^= n
	}
	return ans
}

func CountBits(n int) int {
	c := 0
	for n != 0 {
		n &= n - 1 // Brian Kernighan trick
		c++
	}
	return c
}
