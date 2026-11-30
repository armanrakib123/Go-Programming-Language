//go:build ignore

package main

// ============================================================================
// বিষয়: Type Sets (ইন্টারফেসকে টাইপের সেট হিসেবে চিন্তা করা)
// ============================================================================
// (ক) কী এবং কেন:
// Go 1.18 থেকে interface দুটি কাজ করে:
//   ১. সাধারণ মেথড সেট (ভ্যালু হিসেবে ব্যবহার করা যায়)
//   ২. Type Set কনস্ট্রেইন্ট (যেমন `~string | ~[]byte`, যা কেবল generic `[T C]`-তে ব্যবহারযোগ্য)
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/07_Type_Sets.go
// ============================================================================

import "fmt"

type OrderedStringer interface {
	~string
	String() string
}

type Tag string

func (t Tag) String() string { return "[" + string(t) + "]" }

func FormatSortedPair[T OrderedStringer](a, b T) string {
	if a < b {
		return a.String() + " < " + b.String()
	}
	return b.String() + " <= " + a.String()
}

func main() {
	fmt.Println(FormatSortedPair(Tag("beta"), Tag("alpha")))
}
