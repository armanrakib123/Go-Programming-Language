package sqlitestore

import (
	"context"
	"fmt"
	"sync"
	"testing"
)

func TestWALKVStore_ConcurrentReadsAndWrites(t *testing.T) {
	if len(RecommendedPragmas()) < 4 {
		t.Fatal("expected recommended pragmas")
	}

	store := NewWALKVStore()
	ctx := context.Background()

	var wg sync.WaitGroup
	// কনকারেন্ট রাইটার ও রিডার চালিয়ে রেস-কন্ডিশন চেক
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			key := fmt.Sprintf("k-%d", idx)
			if err := store.Set(ctx, key, "val"); err != nil {
				t.Errorf("set failed: %v", err)
			}
			_, _ = store.Get(ctx, key)
		}(i)
	}
	wg.Wait()

	val, err := store.Get(ctx, "k-10")
	if err != nil || val != "val" {
		t.Fatalf("expected 'val', got %q, err=%v", val, err)
	}
}
