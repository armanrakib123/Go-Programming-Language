//go:build ignore

package main

// ============================================================================
// বিষয়: Type Embedding ও Generic Embedding (Behaviour Reuse)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/14_Type_Embedding.go
// ============================================================================

import (
	"fmt"
	"sync"
)

// Thread-safe generic container embedding sync.RWMutex
type SafeBox[T any] struct {
	sync.RWMutex
	val T
}

func (b *SafeBox[T]) Set(v T) {
	b.Lock()
	defer b.Unlock()
	b.val = v
}

func (b *SafeBox[T]) Get() T {
	b.RLock()
	defer b.RUnlock()
	return b.val
}

func main() {
	box := &SafeBox[string]{}
	box.Set("production-ready")
	fmt.Println("SafeBox:", box.Get())
}
