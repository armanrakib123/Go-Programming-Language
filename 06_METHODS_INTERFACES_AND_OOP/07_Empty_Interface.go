//go:build ignore

// ============================================================================
// বিষয়: Empty Interface (`interface{}` এবং `any`)
// ============================================================================
// (a) কী এবং কেন:
//     যে ইন্টারফেসে কোনো মেথড নেই (`interface{}`), তাকে Go-র প্রতিটি টাইপই
//     ইমপ্লিমেন্ট করে! Go 1.18 থেকে `any` হলো `interface{}`-এর অফিসিয়াল alias
//     (`type any = interface{}`)।
//
// (b) `any` বনাম Generics (`[T any]`):
//     - Go 1.18-এর আগে `any` দিয়ে জেনেরিক কন্টেইনার বানানো হতো, যা type safety নষ্ট
//       করত এবং heap allocation (boxing) করত।
//     - এখন কেবল তখনই `any` ব্যবহার করুন যখন আসলেই ভিন্ন ভিন্ন অজানা টাইপ রাখতে হয়
//       (যেমন `fmt.Println`, `json.Unmarshal` ডাইনামিক পেলোড, `log/slog` অ্যাট্রিবিউট)।
//     - সমজাতীয় ডেটা স্ট্রাকচারের (Stack, Slice helper) জন্য অবশ্যই **Generics** ব্যবহার করুন।
//
// (c) Google Go Proverb:
//     "`interface{}` says nothing." — Rob Pike
//
// রান করার কমান্ড: go run 06_METHODS_INTERFACES_AND_OOP/07_Empty_Interface.go
// ============================================================================

package main

import "fmt"

// describeValue যেকোনো টাইপের মান গ্রহণ করতে পারে।
func describeValue(v any) {
	fmt.Printf("মান: %-15v | টাইপ: %T\n", v, v)
}

func main() {
	// হেটেরোজিনিয়াস ম্যাপ (যেমন ডাইনামিক JSON অবজেক্ট)
	payload := map[string]any{
		"user_id": 101,
		"name":    "নুসরাত",
		"active":  true,
		"roles":   []string{"admin", "editor"},
	}

	for k, v := range payload {
		fmt.Printf("%-8s -> ", k)
		describeValue(v)
	}

	// সতর্কতা: `[]string` কে সরাসরি `[]any` হিসেবে পাস করা যায় না!
	// মেমোরি লেআউট ভিন্ন (string=16B, any=16B হলেও slice header টাইপ ভিন্ন)।
	names := []string{"রাকিব", "সুমাইয়া"}
	anyNames := make([]any, len(names))
	for i, n := range names {
		anyNames[i] = n // O(n) কপি ও বক্সিং প্রয়োজন হয়
	}
	fmt.Println("Converted []any:", anyNames)
}
