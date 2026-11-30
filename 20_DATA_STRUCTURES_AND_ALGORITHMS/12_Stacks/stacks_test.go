package stacks

import "testing"

func TestStacks(t *testing.T) {
	if !IsValidParentheses("({[]})") || IsValidParentheses("([)]") {
		t.Fatal("parentheses validation failed")
	}
	var ms MinStack
	ms.Push(5)
	ms.Push(2)
	ms.Push(8)
	if ms.GetMin() != 2 {
		t.Fatalf("want min 2, got %d", ms.GetMin())
	}
	ms.Pop()
	ms.Pop()
	if ms.GetMin() != 5 {
		t.Fatalf("want min 5, got %d", ms.GetMin())
	}
}
