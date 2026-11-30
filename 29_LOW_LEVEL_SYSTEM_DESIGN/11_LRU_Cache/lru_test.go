package lrucache

import "testing"

func TestLRUCacheEviction(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	_, _ = c.Get("a") // "a" এখন MRU, "b" হলো LRU
	c.Put("c", 3)     // "b" ইভিক্ট হবে
	if _, ok := c.Get("b"); ok {
		t.Fatal("expected b to be evicted")
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected a=1, got %d %v", v, ok)
	}
}
