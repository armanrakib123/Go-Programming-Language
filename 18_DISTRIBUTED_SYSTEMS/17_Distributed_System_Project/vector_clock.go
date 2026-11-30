package distproject

import "maps"

type VectorClock map[string]int

func (vc VectorClock) Tick(node string) { vc[node]++ }

func (vc VectorClock) Merge(other VectorClock) {
	for k, v := range other {
		if v > vc[k] {
			vc[k] = v
		}
	}
}

func (vc VectorClock) Clone() VectorClock { return maps.Clone(vc) }

// HappensBefore সত্য হয় যখন vc <= other এবং অন্তত একটি এন্ট্রি strictly ছোট।
func (vc VectorClock) HappensBefore(other VectorClock) bool {
	strictlyLess := false
	for k, v := range vc {
		if v > other[k] {
			return false
		}
		if v < other[k] {
			strictlyLess = true
		}
	}
	for k, v := range other {
		if _, ok := vc[k]; !ok && v > 0 {
			strictlyLess = true
		}
	}
	return strictlyLess
}
