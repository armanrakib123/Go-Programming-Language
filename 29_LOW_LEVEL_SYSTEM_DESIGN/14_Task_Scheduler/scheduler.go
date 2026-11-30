package scheduler

import (
	"container/heap"
	"time"
)

type Task struct {
	ID    string
	RunAt time.Time
}

type taskHeap []Task

func (h taskHeap) Len() int           { return len(h) }
func (h taskHeap) Less(i, j int) bool { return h[i].RunAt.Before(h[j].RunAt) }
func (h taskHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *taskHeap) Push(x any)        { *h = append(*h, x.(Task)) }
func (h *taskHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

type Scheduler struct{ h taskHeap }

func (s *Scheduler) Schedule(t Task) { heap.Push(&s.h, t) }

func (s *Scheduler) PopDue(now time.Time) []Task {
	var due []Task
	for s.h.Len() > 0 && !s.h[0].RunAt.After(now) {
		due = append(due, heap.Pop(&s.h).(Task))
	}
	return due
}
