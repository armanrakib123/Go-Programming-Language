//go:build ignore

package main

// ============================================================================
// বিষয়: Generic Stack (`Stack[T]` — O(1) Push, Pop, Peek)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/09_Generic_Stack.go
// ============================================================================

import "fmt"

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return top, true
}

func main() {
	st := &Stack[string]{}
	st.Push("task-1")
	st.Push("task-2")
	for {
		val, ok := st.Pop()
		if !ok {
			break
		}
		fmt.Println("Popped:", val)
	}
}
