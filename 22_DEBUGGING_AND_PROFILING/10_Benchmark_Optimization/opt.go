package benchopt

import "strconv"

func IntsToCSVNaive(nums []int) string {
	s := ""
	for i, n := range nums {
		if i > 0 {
			s += ","
		}
		s += strconv.Itoa(n)
	}
	return s
}

func IntsToCSVFast(nums []int) string {
	b := make([]byte, 0, len(nums)*4)
	for i, n := range nums {
		if i > 0 {
			b = append(b, ',')
		}
		b = strconv.AppendInt(b, int64(n), 10)
	}
	return string(b)
}
