package intervals

import "testing"

func TestIntervals(t *testing.T) {
	m := Merge([][2]int{{1, 3}, {2, 6}, {8, 10}})
	if len(m) != 2 || m[0] != [2]int{1, 6} {
		t.Fatalf("merge failed: %v", m)
	}
	if MinMeetingRooms([][2]int{{0, 30}, {5, 10}, {15, 20}}) != 2 {
		t.Fatal("expected 2 meeting rooms")
	}
}
