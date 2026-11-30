//go:build ignore

package main

// ============================================================================
// বিষয়: Type Constraints (ইন্টারফেস-ভিত্তিক কনস্ট্রেইন্ট)
// ============================================================================
// (ক) কী এবং কেন:
// `any` নিলে `T`-এর ওপর কোনো মেথড বা অপারেটর চালানো যায় না। Constraint দিয়ে
// কম্পাইলারকে জানানো হয় `T`-এর কী কী ক্ষমতা থাকতে হবে।
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/04_Type_Constraints.go
// ============================================================================

import "fmt"

type Stringer interface {
	String() string
}

type User struct{ Name string }

func (u User) String() string { return "User(" + u.Name + ")" }

func PrintAll[T Stringer](items []T) {
	for _, it := range items {
		fmt.Println(it.String())
	}
}

func main() {
	PrintAll([]User{{Name: "নুসরাত"}, {Name: "সাদ"}})
}
