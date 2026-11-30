//go:build ignore

// ============================================================================
// বিষয়: অ্যাড্রেস অপারেটর (`&`) এবং Addressability
// ============================================================================
// (a) কী এবং কেন:
//     `&` অপারেটর একটি addressable ভ্যালুর মেমোরি ঠিকানা রিটার্ন করে।
//     কিন্তু Go-তে সব কিছুর মেমোরি ঠিকানা নেওয়া যায় না (যেমন literal বা map element)!
//     কেন যায় না তা জানা FAANG ইন্টারভিউয়ের জন্য অত্যন্ত জরুরি।
//
// (b) গুরুত্বপূর্ণ নিয়ম (Addressability Rules):
//     Addressable: ভ্যারিয়েবল (`&x`), slice-এর এলিমেন্ট (`&s[0]`), struct-এর ফিল্ড (`&u.Name`),
//                  pointer dereference (`&*p`), array-এর এলিমেন্ট (`&arr[0]`)।
//     NOT Addressable: constants (`&42`), string-এর বাইট (`&str[0]`),
//                      map-এর ভ্যালু (`&m["key"]`) — কারণ map rehash হলে মেমোরি ঠিকানা বদলে যায়!
//
// (c) Rust প্যারালাল:
//     Rust-এ `&m.get("key")` রেফারেন্স রিটার্ন করে কারণ Rust-এর borrow checker নিশ্চিত করে
//     যে রেফারেন্স বেঁচে থাকা অবস্থায় map mutate হবে না। Go-তে map dynamic resize হওয়ায়
//     `&m["key"]` নিষিদ্ধ (compile error দেয়)।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/02_Address_Operator.go
// ============================================================================

package main

import "fmt"

type User struct {
	ID   int
	Name string
}

func main() {
	// ১. ভ্যারিয়েবলের অ্যাড্রেস নেওয়া যায়
	x := 42
	px := &x
	fmt.Printf("ভ্যারিয়েবলের অ্যাড্রেস: %p, মান: %d\n", px, *px)

	// ২. Composite Literal-এর সরাসরি অ্যাড্রেস নেওয়া (Go-তে বিশেষ সুবিধা)
	// এটি Heap বা Stack-এ অ্যালোকেট হয়ে তার পয়েন্টার দেয়।
	uPtr := &User{ID: 1, Name: "তানভীর"}
	fmt.Printf("Struct pointer: %+v (Address: %p)\n", *uPtr, uPtr)

	// ৩. Struct field-এর অ্যাড্রেস নেওয়া যায়
	namePtr := &uPtr.Name
	*namePtr = "তানভীর আহমেদ"
	fmt.Printf("Field pointer দিয়ে আপডেট: %s\n", uPtr.Name)

	// ৪. Slice element-এর অ্যাড্রেস নেওয়া যায় (কিন্তু append করলে slice reallocate হতে পারে!)
	nums := []int{10, 20, 30}
	elemPtr := &nums[1]
	*elemPtr = 200
	fmt.Printf("Slice element আপডেটের পর: %v\n", nums)

	// সতর্কতা: append করে capacity বাড়ালে nums নতুন backing array-তে চলে যাবে,
	// তখন elemPtr পুরোনো backing array-কে পয়েন্ট করে থাকবে (stale pointer trap)!
	nums = append(nums, 40, 50, 60, 70)
	*elemPtr = 999 // এটি নতুন nums slice-কে বদলাবে না!
	fmt.Printf("Append-এর পর nums: %v, কিন্তু *elemPtr (পুরোনো অ্যারে): %d\n", nums, *elemPtr)

	// ৫. Map element-এর অ্যাড্রেস নেওয়া যায় না:
	// m := map[string]int{"a": 1}
	// p := &m["a"] // COMPILE ERROR: cannot take the address of m["a"]
	// সমাধান: Map-এ সরাসরি pointer স্টোর করুন: map[string]*User
	users := map[string]*User{
		"admin": {ID: 10, Name: "সাদিয়া"},
	}
	users["admin"].Name = "সাদিয়া ইসলাম" // বৈধ! কারণ map-এ *User সংরক্ষিত আছে
	fmt.Printf("Map-এ পয়েন্টার স্টোর করে আপডেট: %+v\n", *users["admin"])
}
