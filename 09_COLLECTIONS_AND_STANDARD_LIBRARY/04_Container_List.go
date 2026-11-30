//go:build ignore

package main

// ============================================================================
// বিষয়: `container/list` (বিল্ট-ইন Doubly Linked List — LRU Cache-এর ভিত্তি)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/04_Container_List.go
// ============================================================================

import (
	"container/list"
	"fmt"
)

func main() {
	l := list.New()
	e1 := l.PushBack("A")
	e2 := l.PushBack("B")
	l.PushFront("Z")
	l.MoveToFront(e2) // O(1) MoveToFront — ঠিক LRU Cache-এর মতো!
	_ = e1

	for e := l.Front(); e != nil; e = e.Next() {
		fmt.Print(e.Value, " ")
	}
	fmt.Println()
}
