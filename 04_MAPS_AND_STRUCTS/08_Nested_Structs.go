//go:build ignore

package main

// ============================================================================
// বিষয়: Nested Structs (স্ট্রাক্টের ভেতরে স্ট্রাক্ট)
// ============================================================================
// (ক) কী এবং কেন:
// জটিল ডোমেইন অবজেক্ট (যেমন Order-এর ভেতর Address ও LineItems) মডেল করতে
// নেস্টেড স্ট্রাক্ট ব্যবহৃত হয়।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/08_Nested_Structs.go
// ============================================================================

import "fmt"

type Address struct {
	City    string
	Country string
}

type Customer struct {
	Name    string
	Address Address
}

func main() {
	c := Customer{
		Name:    "ফারহান",
		Address: Address{City: "Dhaka", Country: "Bangladesh"},
	}
	fmt.Printf("%s থাকেন %s, %s-এ\n", c.Name, c.Address.City, c.Address.Country)
}
