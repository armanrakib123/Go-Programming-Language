//go:build ignore

// ============================================================================
// বিষয়: ভ্যালু রিসিভার ও মেথড সেট (Value Receivers & Method Sets)
// ============================================================================
// (a) কী এবং কেন:
//     Value Receiver (`func (t T) Method()`) রিসিভারের একটি কপির ওপর কাজ করে।
//     তাই মেথডের ভেতরে `t`-এর ফিল্ড পরিবর্তন করলে আসল ভ্যারিয়েবল পরিবর্তিত হয় না।
//
// (b) Method Set নিয়ম (Go Spec — ইন্টারভিউয়ের জন্য অত্যন্ত জরুরি!):
//     - টাইপ `T`-এর Method Set-এ কেবল `T` (Value) রিসিভারের মেথড থাকে।
//     - টাইপ `*T`-এর Method Set-এ `T` (Value) এবং `*T` (Pointer) **উভয়** রিসিভারের মেথড থাকে!
//     অর্থাৎ Value Receiver-এর মেথড `T` এবং `*T` উভয়ের মাধ্যমেই ইন্টারফেস স্যাটিসফাই করে।
//
// রান করার কমান্ড: go run 06_METHODS_INTERFACES_AND_OOP/02_Value_Receiver.go
// ============================================================================

package main

import "fmt"

type Vector2D struct {
	X, Y float64
}

// Add একটি immutable অপারেশন — ভ্যালু রিসিভার ব্যবহার করে নতুন Vector2D রিটার্ন করে।
func (v Vector2D) Add(other Vector2D) Vector2D {
	return Vector2D{X: v.X + other.X, Y: v.Y + other.Y}
}

// TryScale ভ্যালু রিসিভার হওয়ায় আসল ভ্যারিয়েবল পরিবর্তন করতে পারে না।
func (v Vector2D) TryScale(factor float64) {
	v.X *= factor
	v.Y *= factor
}

func main() {
	v1 := Vector2D{X: 3, Y: 4}
	v2 := Vector2D{X: 1, Y: 2}

	v3 := v1.Add(v2)
	fmt.Printf("v1 + v2 = %+v\n", v3)

	// কপি পরিবর্তন হওয়ায় v1 অপরিবর্তিত থাকবে
	v1.TryScale(10)
	fmt.Printf("TryScale(10)-এর পর v1 (অপরিবর্তিত): %+v\n", v1)

	// *Vector2D পয়েন্টারের মাধ্যমেও Value Receiver মেথড কল করা যায়
	pv := &v1
	fmt.Printf("পয়েন্টার দিয়ে Value Receiver কল: %+v\n", pv.Add(v2))
}
