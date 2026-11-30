package lb

import "sync/atomic"

type RoundRobin struct {
	backends []string
	idx      atomic.Uint64
}

func NewRoundRobin(backends []string) *RoundRobin {
	return &RoundRobin{backends: backends}
}

func (r *RoundRobin) Next() string {
	n := r.idx.Add(1) - 1
	return r.backends[n%uint64(len(r.backends))]
}
