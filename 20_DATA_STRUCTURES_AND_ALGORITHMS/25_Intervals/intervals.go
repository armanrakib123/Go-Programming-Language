package intervals

import (
	"cmp"
	"slices"
)

func Merge(iv [][2]int) [][2]int {
	if len(iv) <= 1 {
		return iv
	}
	s := slices.Clone(iv)
	slices.SortFunc(s, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })
	res := [][2]int{s[0]}
	for _, cur := range s[1:] {
		last := &res[len(res)-1]
		if cur[0] <= last[1] {
			last[1] = max(last[1], cur[1])
		} else {
			res = append(res, cur)
		}
	}
	return res
}

func MinMeetingRooms(iv [][2]int) int {
	starts := make([]int, len(iv))
	ends := make([]int, len(iv))
	for i, x := range iv {
		starts[i], ends[i] = x[0], x[1]
	}
	slices.Sort(starts)
	slices.Sort(ends)
	rooms, eIdx := 0, 0
	for _, s := range starts {
		if s < ends[eIdx] {
			rooms++
		} else {
			eIdx++
		}
	}
	return rooms
}
