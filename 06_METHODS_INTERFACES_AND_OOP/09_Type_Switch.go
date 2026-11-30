//go:build ignore

package main

// ============================================================================
// বিষয়: Type Switch (একটি ইন্টারফেসের ভেতরে কী টাইপ আছে তা নিরাপদে যাচাই করা)
// ============================================================================
// (ক) কী এবং কেন:
// যখন একটি interface (যেমন `any`) একাধিক টাইপের মান ধারণ করতে পারে, তখন
// আলাদা আলাদা টাইপের জন্য আলাদা লজিক চালাতে `type switch` ব্যবহার করা হয়।
// এটি একাধিক `if v, ok := x.(T)` লেখার চেয়ে অনেক পরিষ্কার ও নিরাপদ।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - `switch v := x.(type)` কেবল `switch`-এর ভেতরেই লেখা যায়, বাইরে নয়।
// - একই `case` এ একাধিক টাইপ (`case int, int64:`) দেওয়া যায়, তবে সেক্ষেত্রে `v`-এর
//   টাইপ original interface-ই থাকে, কোনো নির্দিষ্ট concrete টাইপ নয়।
//
// (গ) রান করার কমান্ড:
// go run 06_METHODS_INTERFACES_AND_OOP/09_Type_Switch.go
// ============================================================================

import "fmt"

type PaymentEvent struct {
	OrderID string
	Amount  float64
}

func inspectValue(val any) {
	switch v := val.(type) {
	case nil:
		fmt.Println("মানটি nil (কোনো টাইপ বা ভ্যালু নেই)")
	case int:
		fmt.Printf("ইন্টিজার: %d (দ্বিগুণ = %d)\n", v, v*2)
	case string:
		fmt.Printf("স্ট্রিং: %q (বাইট দৈর্ঘ্য = %d)\n", v, len(v))
	case bool, float64:
		// একাধিক টাইপ একসাথে হলে v-এর টাইপ মূল interface (`any`) থাকে
		fmt.Printf("বুলিয়ান অথবা ফ্লোট: %v (টাইপ: %T)\n", v, v)
	case PaymentEvent:
		fmt.Printf("পেমেন্ট ইভেন্ট -> অর্ডার: %s, পরিমাণ: %.2f\n", v.OrderID, v.Amount)
	default:
		fmt.Printf("অজানা টাইপ (%T): %v\n", v, v)
	}
}

func main() {
	values := []any{
		nil,
		42,
		"Google Go",
		true,
		99.95,
		PaymentEvent{OrderID: "ORD-101", Amount: 2500.50},
		[]int{1, 2, 3},
	}

	for _, item := range values {
		inspectValue(item)
	}
}
