package appletagged

import (
	"reflect"
	"sync"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	got := GroupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"})
	if len(got) != 3 {
		t.Fatalf("expected 3 groups, got %d", len(got))
	}
}

func TestProductExceptSelf(t *testing.T) {
	got := ProductExceptSelf([]int{1, 2, 3, 4})
	want := []int{24, 12, 8, 6}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestWordBreak(t *testing.T) {
	if !WordBreak("applepenapple", []string{"apple", "pen"}) {
		t.Fatal("expected true")
	}
	if WordBreak("catsandog", []string{"cats", "dog", "sand", "and", "cat"}) {
		t.Fatal("expected false")
	}
}

func TestHitCounter(t *testing.T) {
	hc := NewHitCounter()
	hc.Hit(1)
	hc.Hit(2)
	hc.Hit(3)
	if got := hc.GetHits(4); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}
	hc.Hit(300)
	if got := hc.GetHits(300); got != 4 {
		t.Fatalf("got %d, want 4", got)
	}
	if got := hc.GetHits(301); got != 3 {
		t.Fatalf("got %d, want 3", got)
	}

	// কনকারেন্সি সেফটি টেস্ট
	var wg sync.WaitGroup
	hcConc := NewHitCounter()
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			hcConc.Hit(500)
		}()
	}
	wg.Wait()
	if got := hcConc.GetHits(500); got != 50 {
		t.Fatalf("concurrent hits got %d, want 50", got)
	}
}
