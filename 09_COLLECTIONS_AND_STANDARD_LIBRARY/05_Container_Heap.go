//go:build ignore

package main

// ============================================================================
// বিষয়: `container/heap` (Priority Queue / Min-Heap — Dijkstra ও Top-K-তে অপরিহার্য)
// ============================================================================
// (ক) কী এবং কেন:
// `heap.Interface` হলো `sort.Interface` + `Push(any)` + `Pop() any`।
// মনে রাখবেন: `heap.Pop(&pq)` কল করতে হবে, `pq.Pop()` সরাসরি নয়!
//
// (গ) রান করার কমান্ড:
// go run 09_COLLECTIONS_AND_STANDARD_LIBRARY/05_Container_Heap.go
// ============================================================================

import (
	"container/heap"
	"fmt"
)

type IntMinHeap []int

func (h IntMinHeap) Len() int           { return len(h) }
func (h IntMinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntMinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *IntMinHeap) Push(x any)        { *h = append(*h, x.(int)) }
func (h *IntMinHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func main() {
	h := &IntMinHeap{5, 1, 9, 3}
	heap.Init(h)
	heap.Push(h, 2)
	for h.Len() > 0 {
		fmt.Print(heap.Pop(h), " ")
	}
	fmt.Println()
}
