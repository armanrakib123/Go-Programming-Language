//go:build ignore

// ============================================================================
// বিষয়: পয়েন্টার ও মেমোরি অনুশীলনী (FAANG-Style Coding Exercises)
// ============================================================================
// (a) কী এবং কেন:
//     পয়েন্টার, nil safety, double pointer (in-place linked list deletion),
//     এবং zero-allocation বাফার রিইউজের বাস্তব প্রয়োগ অনুশীলন।
//
// (b) অনুশীলনী তালিকা:
//     ১. Double Pointer (`**Node`) দিয়ে Linus Torvalds-স্টাইল Linked List থেকে নোড রিমুভ।
//     ২. In-place Slice Filter (Zero extra heap allocation)।
//     ৩. `sync.Pool` দিয়ে মেমোরি অ্যালোকেশন কমানোর ডেমো।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/15_Exercises.go
// ============================================================================

package main

import (
	"bytes"
	"fmt"
	"sync"
)

// --- অনুশীলনী ১: Pointer-to-Pointer দিয়ে Linked List থেকে সব ম্যাচিং মান মুছে ফেলা ---
// FAANG ইন্টারভিউ টিপ: prev ও curr দুটি পয়েন্টার এবং head স্পেশাল কেস লেখার চেয়ে
// `pp := &head` (`**Node`) ব্যবহার করলে কোনো special-case ছাড়াই ক্লিন কোড লেখা যায়!
type Node struct {
	Val  int
	Next *Node
}

func removeElements(head *Node, target int) *Node {
	pp := &head // pp হলো বর্তমান পয়েন্টার লিংকটির ঠিকানা
	for *pp != nil {
		if (*pp).Val == target {
			*pp = (*pp).Next // সরাসরি আগের নোডের Next (অথবা head) আপডেট হয়ে যায়!
		} else {
			pp = &((*pp).Next)
		}
	}
	return head
}

func printList(head *Node) {
	for curr := head; curr != nil; curr = curr.Next {
		fmt.Printf("%d -> ", curr.Val)
	}
	fmt.Println("nil")
}

// --- অনুশীলনী ২: Zero-Allocation In-Place Filter ---
// নতুন স্লাইস অ্যালোকেট না করে একই backing array পুনর্ব্যবহার করে জোড় সংখ্যা ফিল্টার।
func filterEvenInPlace(nums []int) []int {
	res := nums[:0] // length 0, কিন্তু একই backing array এবং capacity!
	for _, v := range nums {
		if v%2 == 0 {
			res = append(res, v)
		}
	}
	return res
}

// --- অনুশীলনী ৩: sync.Pool দিয়ে Buffer পুনর্ব্যবহার ---
var bufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

func formatLog(user string, code int) string {
	buf := bufferPool.Get().(*bytes.Buffer)
	buf.Reset() // আগের ডেটা মুছে পরিষ্কার করা জরুরি!
	defer bufferPool.Put(buf)

	fmt.Fprintf(buf, "USER=%s STATUS=%d", user, code)
	return buf.String()
}

func main() {
	// টেস্ট ১: Linus-style double pointer deletion
	head := &Node{1, &Node{2, &Node{6, &Node{3, &Node{6, nil}}}}}
	fmt.Print("আগের লিস্ট: ")
	printList(head)
	head = removeElements(head, 6)
	fmt.Print("6 মুছে ফেলার পর: ")
	printList(head)

	// টেস্ট ২: Zero-alloc in-place filter
	data := []int{1, 2, 3, 4, 5, 6, 7, 8}
	evens := filterEvenInPlace(data)
	fmt.Printf("In-place জোড় সংখ্যা: %v (capacity=%d)\n", evens, cap(evens))

	// টেস্ট ৩: sync.Pool
	fmt.Println("Pooled log:", formatLog("nafis", 200))
	fmt.Println("Pooled log:", formatLog("farhana", 404))
}
