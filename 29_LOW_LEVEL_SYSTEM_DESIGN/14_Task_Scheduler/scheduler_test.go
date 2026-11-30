package scheduler

import (
	"testing"
	"time"
)

func TestSchedulerOrder(t *testing.T) {
	s := &Scheduler{}
	now := time.Now()
	s.Schedule(Task{ID: "later", RunAt: now.Add(time.Minute)})
	s.Schedule(Task{ID: "now", RunAt: now.Add(-time.Second)})
	due := s.PopDue(now)
	if len(due) != 1 || due[0].ID != "now" {
		t.Fatalf("unexpected due tasks: %+v", due)
	}
}
