package templates

// FenwickTree (Binary Indexed Tree) — O(log n) Point Update & Prefix Sum
type FenwickTree struct {
	tree []int
}

func NewFenwickTree(n int) *FenwickTree {
	return &FenwickTree{tree: make([]int, n+1)}
}

func (f *FenwickTree) Add(idx, delta int) {
	for i := idx + 1; i < len(f.tree); i += i & -i {
		f.tree[i] += delta
	}
}

func (f *FenwickTree) PrefixSum(idx int) int {
	sum := 0
	for i := idx + 1; i > 0; i -= i & -i {
		sum += f.tree[i]
	}
	return sum
}

func (f *FenwickTree) RangeSum(l, r int) int {
	if l == 0 {
		return f.PrefixSum(r)
	}
	return f.PrefixSum(r) - f.PrefixSum(l-1)
}
