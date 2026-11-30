//go:build ignore

package main

// ============================================================================
// বিষয়: Generic Data Structures (Singly Linked List ও Set)
// ============================================================================
// (ক) কী এবং কেন:
// যেকোনো টাইপের জন্য Type-safe Linked List বা Set একবার লিখে সবখানে ব্যবহার করা।
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/08_Generic_Data_Structures.go
// ============================================================================

import "fmt"

type Set[T comparable] struct {
	m map[T]struct{}
}

func NewSet[T comparable]() *Set[T] {
	return &Set[T]{m: make(map[T]struct{})}
}

func (s *Set[T]) Add(v T)      { s.m[v] = struct{}{} }
func (s *Set[T]) Has(v T) bool { _, ok := s.m[v]; return ok }
func (s *Set[T]) Len() int     { return len(s.m) }

func main() {
	s := NewSet[string]()
	s.Add("Google")
	s.Add("DeepMind")
	s.Add("Google")
	fmt.Println("Set size:", s.Len(), "| Has Google?", s.Has("Google"))
}
