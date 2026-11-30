//go:build ignore

package main

// ============================================================================
// বিষয়: Structs (কাস্টম ডেটা মডেলিং ও Value Semantics)
// ============================================================================
// (ক) কী এবং কেন:
// Struct হলো ভিন্ন ভিন্ন টাইপের ফিল্ড একসাথে রাখার user-defined composite type।
// Go-তে `struct` ডিফল্টভাবে value type — অর্থাৎ কপি করলে স্বাধীন কপি তৈরি হয়।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/05_Structs.go
// ============================================================================

import "fmt"

type Engineer struct {
	ID    int
	Name  string
	Level string
}

func main() {
	e1 := Engineer{ID: 101, Name: "সাকিব", Level: "L5 Senior"}
	e2 := e1 // পুরো struct কপি হলো
	e2.Name = "নাবিল"

	fmt.Println("e1:", e1)
	fmt.Println("e2:", e2)
}
