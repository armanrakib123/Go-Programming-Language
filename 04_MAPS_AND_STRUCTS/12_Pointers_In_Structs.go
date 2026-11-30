//go:build ignore

package main

// ============================================================================
// বিষয়: Pointers In Structs (Linked List, Tree ও Optional Fields)
// ============================================================================
// (ক) কী এবং কেন:
// একটি struct সরাসরি নিজেকে ফিল্ড হিসেবে রাখতে পারে না (অসীম সাইজ হয়ে যাবে),
// কিন্তু নিজের **pointer** (`*Node`) রাখতে পারে—এভাবেই Linked List ও Tree তৈরি হয়।
// এছাড়া JSON PATCH-এ "ফিল্ড দেওয়া হয়নি (`nil`)" বনাম "শূন্য দেওয়া হয়েছে (`0`)"
// আলাদা করতে `*int` / `*string` ব্যবহৃত হয়।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/12_Pointers_In_Structs.go
// ============================================================================

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func main() {
	head := &ListNode{Val: 1, Next: &ListNode{Val: 2, Next: &ListNode{Val: 3}}}
	for cur := head; cur != nil; cur = cur.Next {
		fmt.Printf("%d -> ", cur.Val)
	}
	fmt.Println("nil")
}
