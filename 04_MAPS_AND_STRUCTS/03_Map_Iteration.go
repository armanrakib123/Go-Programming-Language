//go:build ignore

package main

// ============================================================================
// বিষয়: Map Iteration (নন-ডিটারমিনিস্টিক অর্ডার ও সর্টেড ট্রাভার্সাল)
// ============================================================================
// (ক) কী এবং কেন:
// Go runtime ইচ্ছাকৃতভাবে map iteration-এর অর্ডার প্রতিবার randomize করে, যাতে
// ডেভেলপাররা ভুল করে hash order-এর ওপর নির্ভর না করে। নির্দিষ্ট অর্ডারে প্রিন্ট বা
// প্রসেস করতে চাইলে keys-গুলো slice-এ নিয়ে `slices.Sort` করতে হয়।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/03_Map_Iteration.go
// ============================================================================

import (
	"fmt"
	"slices"
)

func main() {
	ranks := map[string]int{"Go": 1, "Rust": 2, "C++": 3, "Python": 4}

	keys := make([]string, 0, len(ranks))
	for k := range ranks {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	fmt.Println("Deterministic sorted iteration:")
	for _, k := range keys {
		fmt.Printf("%s -> %d\n", k, ranks[k])
	}
}
