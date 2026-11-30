package greedy

// CanJump (Jump Game) — O(n) Time, O(1) Space
func CanJump(nums []int) bool {
	farthest := 0
	for i, step := range nums {
		if i > farthest {
			return false
		}
		if i+step > farthest {
			farthest = i + step
		}
	}
	return true
}

// CanCompleteCircuit (Gas Station) — O(n) Time, O(1) Space
func CanCompleteCircuit(gas, cost []int) int {
	total, tank, start := 0, 0, 0
	for i := range gas {
		diff := gas[i] - cost[i]
		total += diff
		tank += diff
		if tank < 0 {
			start = i + 1
			tank = 0
		}
	}
	if total < 0 {
		return -1
	}
	return start
}
