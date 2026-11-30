//go:build ignore

package main

// ============================================================================
// বিষয়: Reflection-এর মৌলিক ধারণা (Runtime Type & Value Inspection)
// ============================================================================
// (ক) কী এবং কেন:
// `encoding/json`, `fmt`, ORM, ও Dependency Injection ফ্রেমওয়ার্কগুলো রানটাইমে
// অজানা টাইপ পরিদর্শন করতে Reflection ব্যবহার করে।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - "Clear is better than clever. Reflection is never clear." — Rob Pike।
// - Reflection টাইপ সেফটি হারায় এবং ডাইরেক্ট কোডের চেয়ে ১০-১০০x ধীর; পারফরম্যান্স
//   ক্রিটিক্যাল পাথে Generics বা Code Generation (`go generate`) ব্যবহার করুন।
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/12_Reflection.go
// ============================================================================

import (
	"fmt"
	"reflect"
)

func describe(x any) {
	t := reflect.TypeOf(x)
	v := reflect.ValueOf(x)
	fmt.Printf("Type=%v, Kind=%v, Value=%v\n", t, v.Kind(), v)
}

func main() {
	describe(42)
	describe("FAANG")
	describe([]int{1, 2, 3})
}
