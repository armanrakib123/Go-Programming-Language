//go:build ignore

// ============================================================================
// বিষয়: Nil পয়েন্টার এবং সেফটি প্যাটার্ন (Nil Pointers & Guard Patterns)
// ============================================================================
// (a) কী এবং কেন:
//     Go-তে একটি পয়েন্টার ভ্যারিয়েবল ডিক্লেয়ার করে মান না দিলে তার মান হয় `nil`।
//     `nil` মানে এটি মেমোরির কোনো বৈধ ঠিকানাকে নির্দেশ করছে না (zero memory address `0x0`)।
//     `nil` পয়েন্টার dereference করলে প্রোগ্রাম ক্র্যাশ (panic) করে।
//
// (b) Rust প্যারালাল:
//     Rust-এ `null`/`nil` রেফারেন্স নেই; তার বদলে `Option<&T>` আছে যা কম্পাইল টাইমেই
//     আপনাকে `None` কেস হ্যান্ডেল করতে বাধ্য করে ("Billion Dollar Mistake" সমাধান)।
//     Go-তে পয়েন্টার nilable, তাই প্রোডাকশন কোডে সবসময় explicit `if p == nil` গার্ড
//     এবং safe helper ব্যবহার করা জরুরি।
//
// (c) FAANG ইন্টারভিউ টিপস:
//     - Go-তে nil pointer receiver মেথড কল করা যায় যদি মেথড ভেতরে nil হ্যান্ডেল করে!
//       (যেমন Linked List বা Tree নোডে `func (n *Node) Len() int`)।
//     - Optional field বোঝাতে (যেমন JSON PATCH রিকোয়েস্টে "0 পাঠানো হয়েছে নাকি ফিল্ড পাঠানোই হয়নি")
//       `*int` বা `*string` ব্যবহার করা হয়।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/04_Nil_Pointers.go
// ============================================================================

package main

import "fmt"

// ListNode একটি সিঙ্গলি লিংকড লিস্ট নোড।
type ListNode struct {
	Val  int
	Next *ListNode
}

// Sum মেথডটি nil receiver-ও নিরাপদে হ্যান্ডেল করতে পারে।
func (n *ListNode) Sum() int {
	if n == nil {
		return 0 // বেস কেস: nil পয়েন্টার পেলে panic না করে 0 রিটার্ন করে
	}
	return n.Val + n.Next.Sum()
}

// ValueOr একটি জেনেরিক helper ফাংশন (Rust-এর `unwrap_or`-এর মতো)।
func ValueOr[T any](ptr *T, fallback T) T {
	if ptr == nil {
		return fallback
	}
	return *ptr
}

// UpdateProfilePatch দেখায় কীভাবে JSON PATCH-এ nil pointer দিয়ে "not provided" বোঝায়।
type ProfilePatch struct {
	Name *string
	Age  *int
}

func main() {
	// ১. Uninitialized pointer হলো nil
	var p *int
	fmt.Printf("p == nil ? %v\n", p == nil)

	// নিচের লাইনটি আনকমেন্ট করলে panic হবে:
	// fmt.Println(*p) // panic: runtime error: invalid memory address or nil pointer dereference

	// ২. Safe dereference with guard
	fmt.Printf("Safe value with fallback: %d\n", ValueOr(p, -1))

	val := 77
	p = &val
	fmt.Printf("Safe value when non-nil: %d\n", ValueOr(p, -1))

	// ৩. Nil receiver pattern (Linked List)
	head := &ListNode{
		Val: 10,
		Next: &ListNode{
			Val:  20,
			Next: &ListNode{Val: 30},
		},
	}
	var emptyList *ListNode
	fmt.Printf("List sum: %d, Empty list sum: %d\n", head.Sum(), emptyList.Sum())

	// ৪. Optional patch fields (0 vs nil পার্থক্য)
	zeroAge := 0
	patch := ProfilePatch{Name: nil, Age: &zeroAge}
	if patch.Name == nil {
		fmt.Println("Name পাঠানো হয়নি — আগের নাম অপরিবর্তিত থাকবে")
	}
	if patch.Age != nil {
		fmt.Printf("Age আপডেট করা হয়েছে: %d\n", *patch.Age)
	}
}
