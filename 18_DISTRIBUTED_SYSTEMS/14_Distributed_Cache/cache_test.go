package distcache

import "testing"

func TestShardedCache(t *testing.T) {
	c := NewShardedCache(8)
	c.Set("k1", "v1")
	if v, ok := c.Get("k1"); !ok || v != "v1" {
		t.Fatalf("got %q %v", v, ok)
	}
}
