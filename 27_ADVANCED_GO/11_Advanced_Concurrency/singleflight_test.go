package advconc

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSingleFlightDeduplicates(t *testing.T) {
	var g SingleFlight[string]
	var calls atomic.Int32
	var wg sync.WaitGroup

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := g.Do("hot-key", func() (string, error) {
				calls.Add(1)
				time.Sleep(15 * time.Millisecond)
				return "shared-result", nil
			})
			if err != nil || v != "shared-result" {
				t.Errorf("unexpected: %q %v", v, err)
			}
		}()
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("expected fn to run once, ran %d times", calls.Load())
	}
}
