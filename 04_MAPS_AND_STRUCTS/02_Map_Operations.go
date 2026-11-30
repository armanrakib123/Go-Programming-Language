//go:build ignore

package main

// ============================================================================
// বিষয়: Map Operations (Comma-OK Idiom, Delete, Set Pattern)
// ============================================================================
// (ক) কী এবং কেন:
// ম্যাপে কোনো key না থাকলেও `m[key]` zero value দেয়। তাই key সত্যিই আছে নাকি
// zero value রিটার্ন হলো তা বুঝতে `val, ok := m[key]` (comma-ok idiom) লাগে।
// Go-তে আলাদা `Set` নেই—`map[T]struct{}` ব্যবহার করলে value শূন্য বাইট নেয়!
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/02_Map_Operations.go
// ============================================================================

import "fmt"

func main() {
	inventory := map[string]int{"laptop": 5, "mouse": 0}

	if qty, ok := inventory["mouse"]; ok {
		fmt.Println("mouse পাওয়া গেছে, সংখ্যা:", qty)
	}
	if _, ok := inventory["keyboard"]; !ok {
		fmt.Println("keyboard ম্যাপে নেই!")
	}

	delete(inventory, "mouse") // না থাকলেও panic করে না
	fmt.Println("delete-এর পর:", inventory)

	// 0-byte Set Pattern: map[string]struct{}
	visited := make(map[string]struct{})
	visited["node-1"] = struct{}{}
	if _, seen := visited["node-1"]; seen {
		fmt.Println("node-1 আগে ভিজিট করা হয়েছে।")
	}
}
