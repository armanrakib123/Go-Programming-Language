//go:build ignore

package main

// ============================================================================
// বিষয়: Type Parameters ও Type Inference (কখন টাইপ না লিখলেও চলে)
// ============================================================================
// (ক) কী এবং কেন:
// ফাংশন আর্গুমেন্ট থেকে কম্পাইলার টাইপ অনুমান করতে পারলে `MapSlice[int, string](...)`
// এর বদলে সরাসরি `MapSlice(nums, fn)` লেখা যায়। তবে রিটার্ন টাইপ আর্গুমেন্টে না
// থাকলে টাইপ স্পষ্টভাবে বলে দিতে হয়।
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/03_Type_Parameters.go
// ============================================================================

import "fmt"

func MapSlice[In any, Out any](in []In, fn func(In) Out) []Out {
	out := make([]Out, len(in))
	for i, v := range in {
		out[i] = fn(v)
	}
	return out
}

func main() {
	nums := []int{1, 2, 3, 4}
	// টাইপ আর্গুমেন্ট ছাড়াই ইনফারেন্স কাজ করে
	labels := MapSlice(nums, func(n int) string {
		return fmt.Sprintf("#%d", n)
	})
	fmt.Println(labels)
}
