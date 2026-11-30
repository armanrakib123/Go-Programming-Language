//go:build ignore

package main

// ============================================================================
// বিষয়: `container/ring` (Circular Linked List — Moving Window / Round Robin)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/06_Container_Ring.go
// ============================================================================

import (
	"container/ring"
	"fmt"
)

func main() {
	servers := []string{"srv-1", "srv-2", "srv-3"}
	r := ring.New(len(servers))
	for _, s := range servers {
		r.Value = s
		r = r.Next()
	}

	fmt.Println("Round-Robin 5 requests:")
	for i := 0; i < 5; i++ {
		fmt.Println(" -> routed to:", r.Value)
		r = r.Next()
	}
}
