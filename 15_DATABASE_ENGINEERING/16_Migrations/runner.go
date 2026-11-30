package migrations

import (
	"cmp"
	"slices"
)

// Migration একটি ভার্সনড স্কিমা পরিবর্তনের প্রতিনিধিত্ব করে।
type Migration struct {
	Version int
	Name    string
	UpSQL   string
	DownSQL string
}

type Runner struct {
	applied map[int]bool
}

func NewRunner() *Runner { return &Runner{applied: make(map[int]bool)} }

func (r *Runner) ApplyAll(migs []Migration) []int {
	sorted := slices.Clone(migs)
	slices.SortFunc(sorted, func(a, b Migration) int { return cmp.Compare(a.Version, b.Version) })

	var newlyApplied []int
	for _, m := range sorted {
		if !r.applied[m.Version] {
			r.applied[m.Version] = true
			newlyApplied = append(newlyApplied, m.Version)
		}
	}
	return newlyApplied
}
