package googletagged

import (
	"math"
	"reflect"
	"testing"
)

func TestLogger(t *testing.T) {
	l := NewLogger()
	if !l.ShouldPrintMessage(1, "foo") {
		t.Fatal("expected true")
	}
	if !l.ShouldPrintMessage(2, "bar") {
		t.Fatal("expected true")
	}
	if l.ShouldPrintMessage(3, "foo") {
		t.Fatal("expected false at t=3")
	}
	if l.ShouldPrintMessage(10, "foo") {
		t.Fatal("expected false at t=10")
	}
	if !l.ShouldPrintMessage(11, "foo") {
		t.Fatal("expected true at t=11")
	}
}

func TestSnapshotArray(t *testing.T) {
	sa := NewSnapshotArray(3)
	sa.Set(0, 5)
	if id := sa.Snap(); id != 0 {
		t.Fatalf("expected snap 0, got %d", id)
	}
	sa.Set(0, 6)
	sa.Set(0, 8)
	if id := sa.Snap(); id != 1 {
		t.Fatalf("expected snap 1, got %d", id)
	}
	if got := sa.Get(0, 0); got != 5 {
		t.Fatalf("snap 0 expected 5, got %d", got)
	}
	if got := sa.Get(0, 1); got != 8 {
		t.Fatalf("snap 1 expected 8, got %d", got)
	}
	if got := sa.Get(2, 1); got != 0 {
		t.Fatalf("unset index expected 0, got %d", got)
	}
}

func TestCalcEquation(t *testing.T) {
	eqs := [][]string{{"a", "b"}, {"b", "c"}}
	vals := []float64{2.0, 3.0}
	queries := [][]string{{"a", "c"}, {"b", "a"}, {"a", "e"}, {"a", "a"}, {"x", "x"}}
	want := []float64{6.0, 0.5, -1.0, 1.0, -1.0}
	got := CalcEquation(eqs, vals, queries)
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-6 {
			t.Fatalf("query %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestMergeIntervalsAndCalendar(t *testing.T) {
	merged := MergeIntervals([][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}})
	want := [][]int{{1, 6}, {8, 10}, {15, 18}}
	if !reflect.DeepEqual(merged, want) {
		t.Fatalf("got %v, want %v", merged, want)
	}

	cal := NewMyCalendar()
	if !cal.Book(10, 20) || cal.Book(15, 25) || !cal.Book(20, 30) {
		t.Fatal("calendar booking failed")
	}
}

func TestShortestPathWithObstacles(t *testing.T) {
	grid := [][]int{
		{0, 0, 0},
		{1, 1, 0},
		{0, 0, 0},
		{0, 1, 1},
		{0, 0, 0},
	}
	if got := ShortestPathWithObstacles(grid, 1); got != 6 {
		t.Fatalf("got %d, want 6", got)
	}
	gridBlocked := [][]int{
		{0, 1, 1},
		{1, 1, 1},
		{1, 0, 0},
	}
	if got := ShortestPathWithObstacles(gridBlocked, 1); got != -1 {
		t.Fatalf("got %d, want -1", got)
	}
}

func TestMedianFinder(t *testing.T) {
	mf := NewMedianFinder()
	mf.AddNum(1)
	mf.AddNum(2)
	if got := mf.FindMedian(); got != 1.5 {
		t.Fatalf("got %v, want 1.5", got)
	}
	mf.AddNum(3)
	if got := mf.FindMedian(); got != 2.0 {
		t.Fatalf("got %v, want 2.0", got)
	}
}
