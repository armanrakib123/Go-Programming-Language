package metricsdemo

import "slices"

func P99(latenciesMs []float64) float64 {
	if len(latenciesMs) == 0 {
		return 0
	}
	s := slices.Clone(latenciesMs)
	slices.Sort(s)
	idx := int(0.99 * float64(len(s)-1))
	return s[idx]
}
