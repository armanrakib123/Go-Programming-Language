package propbased

import "slices"

func ReverseCopy(s []int) []int {
	out := slices.Clone(s)
	slices.Reverse(out)
	return out
}
