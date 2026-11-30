//go:build ignore

package main

// ============================================================================
// বিষয়: Generic Queue (`Queue[T]` — Ring Buffer বা Head Index দিয়ে O(1) Dequeue)
// ============================================================================
// (খ) FAANG ইন্টারভিউ টিপস:
// `q = q[1:]` বারবার করলে underlying array-এর সামনের মেমরি লিক হতে পারে;
// তাই প্রোডাকশনে `items[head]` শূন্য (`zero`) করে পিরিয়ডিক কম্প্যাক্ট বা
// Ring Buffer ব্যবহার করা হয়।
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/10_Generic_Queue.go
// ============================================================================

import "fmt"

type Queue[T any] struct {
	items []T
}

func (q *Queue[T]) Enqueue(v T) {
	q.items = append(q.items, v)
}

func (q *Queue[T]) Dequeue() (T, bool) {
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	front := q.items[0]
	var zero T
	q.items[0] = zero // GC যেন রেফারেন্স ধরে না রাখে
	q.items = q.items[1:]
	return front, true
}

func main() {
	q := &Queue[int]{}
	q.Enqueue(10)
	q.Enqueue(20)
	q.Enqueue(30)
	for len(q.items) > 0 {
		v, _ := q.Dequeue()
		fmt.Println("Dequeued:", v)
	}
}
