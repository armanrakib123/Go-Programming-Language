package monotonicstack

// DailyTemperatures — O(n) Time, O(n) Space
func DailyTemperatures(temps []int) []int {
	ans := make([]int, len(temps))
	var st []int // indices in decreasing temp order
	for i, t := range temps {
		for len(st) > 0 && temps[st[len(st)-1]] < t {
			prev := st[len(st)-1]
			st = st[:len(st)-1]
			ans[prev] = i - prev
		}
		st = append(st, i)
	}
	return ans
}

// LargestRectangleArea (Histogram) — O(n) Time, O(n) Space
func LargestRectangleArea(heights []int) int {
	var st []int
	maxArea := 0
	for i := 0; i <= len(heights); i++ {
		h := 0
		if i < len(heights) {
			h = heights[i]
		}
		for len(st) > 0 && heights[st[len(st)-1]] >= h {
			height := heights[st[len(st)-1]]
			st = st[:len(st)-1]
			width := i
			if len(st) > 0 {
				width = i - st[len(st)-1] - 1
			}
			if area := height * width; area > maxArea {
				maxArea = area
			}
		}
		st = append(st, i)
	}
	return maxArea
}
