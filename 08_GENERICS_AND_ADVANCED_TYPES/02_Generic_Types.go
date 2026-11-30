//go:build ignore

package main

// ============================================================================
// বিষয়: Generic Types (জেনেরিক Struct ও Result/Pair টাইপ)
// ============================================================================
// (ক) কী এবং কেন:
// কেবল ফাংশন নয়, `struct`-ও জেনেরিক হতে পারে — যেমন API Response wrapper,
// Cache Entry, অথবা Rust-ধাঁচের `Pair[K, V]` বা `Optional[T]`।
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/02_Generic_Types.go
// ============================================================================

import "fmt"

type Pair[K, V any] struct {
	Key   K
	Value V
}

type ApiResponse[T any] struct {
	OK   bool
	Data T
}

func main() {
	p := Pair[string, int]{Key: "latency_ms", Value: 12}
	resp := ApiResponse[[]string]{OK: true, Data: []string{"user1", "user2"}}
	fmt.Printf("Pair=%+v\nResp=%+v\n", p, resp)
}
