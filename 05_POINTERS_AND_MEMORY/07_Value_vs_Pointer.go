//go:build ignore

// ============================================================================
// বিষয়: Value Semantics বনাম Pointer Semantics (কখন কোনটা ব্যবহার করবেন?)
// ============================================================================
// (a) কী এবং কেন:
//     জুনিয়র ডেভেলপাররা মনে করেন "পয়েন্টার মানেই ফাস্ট"। এটি ভুল ধারণা!
//     ছোট ডেটার জন্য Value Semantics প্রায়ই পয়েন্টারের চেয়ে দ্রুত হয় কারণ:
//     - Value স্ট্যাকে থাকে -> GC-কে স্ক্যান করতে হয় না -> CPU cache locality ভালো থাকে।
//     - Pointer ব্যবহার করলে ভ্যালু Heap-এ escape করতে পারে -> GC pressure বাড়ে ও pointer chasing হয়।
//
// (b) সিস্টেমস ইঞ্জিনিয়ারিং নীতি (Bill Kennedy / Go Team Guideline):
//     - Built-in types (`int`, `string`, `bool`, `time.Time`): Value হিসেবে পাস করুন।
//     - Reference-like types (`slice`, `map`, `chan`, `func`, `interface`): Value হিসেবে পাস করুন।
//     - বড় Struct (যেমন > 64 bytes বা মিউটেবল স্ট্যাট/রিসোর্স): Pointer (`*T`) হিসেবে পাস করুন।
//
// রান করার কমান্ড: go run 05_POINTERS_AND_MEMORY/07_Value_vs_Pointer.go
// ============================================================================

package main

import (
	"fmt"
	"unsafe"
)

// SmallPoint মাত্র 16 bytes — Value semantics-এর জন্য আদর্শ (যেমন image.Point)।
type SmallPoint struct {
	X, Y int64
}

func (p SmallPoint) Translate(dx, dy int64) SmallPoint {
	return SmallPoint{X: p.X + dx, Y: p.Y + dy} // ইম্যুটেবল, স্ট্যাকেই থাকে
}

// LargePayload অনেক বড় (প্রায় 8 KB) — প্রতিবার কপি করলে performance কমবে।
type LargePayload struct {
	ID   int64
	Data [1024]int64
}

func ProcessPayload(p *LargePayload) int64 {
	// পয়েন্টার মাত্র 8 bytes কপি করে!
	return p.ID + p.Data[0]
}

// Slice হলো 24-byte header (pointer + len + cap)। Value হিসেবে পাঠালেও
// একই backing array শেয়ার করে, তবে append করলে caller-এর len আপডেট হয় না।
func ModifySliceElements(s []int) {
	if len(s) > 0 {
		s[0] = 777 // backing array পরিবর্তন করে
	}
}

func main() {
	fmt.Printf("SmallPoint size: %d bytes\n", unsafe.Sizeof(SmallPoint{}))
	fmt.Printf("LargePayload size: %d bytes\n", unsafe.Sizeof(LargePayload{}))
	fmt.Printf("Pointer size: %d bytes\n", unsafe.Sizeof((*LargePayload)(nil)))
	fmt.Printf("Slice header size: %d bytes\n", unsafe.Sizeof([]int{}))

	p1 := SmallPoint{X: 3, Y: 4}
	p2 := p1.Translate(2, 5)
	fmt.Printf("p1 (অপরিবর্তিত): %+v, p2: %+v\n", p1, p2)

	payload := &LargePayload{ID: 101}
	payload.Data[0] = 55
	fmt.Println("ProcessPayload ফলাফল:", ProcessPayload(payload))

	nums := []int{1, 2, 3}
	ModifySliceElements(nums)
	fmt.Println("Slice (value হিসেবে পাঠিয়েও element আপডেট):", nums)
}
