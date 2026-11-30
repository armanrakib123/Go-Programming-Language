package unionfind

import "testing"

func TestDSU(t *testing.T) {
	d := NewDSU(5)
	d.Union(0, 1)
	d.Union(1, 2)
	if d.Find(0) != d.Find(2) || d.Count != 3 {
		t.Fatalf("unexpected DSU state: count=%d", d.Count)
	}
	if d.Union(0, 2) {
		t.Fatal("union of same set must return false")
	}
}
