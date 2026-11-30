//go:build ignore

package main

// ============================================================================
// বিষয়: Comparable Structs (কখন দুটি struct `==` দিয়ে তুলনা করা যায়)
// ============================================================================
// (ক) কী এবং কেন:
// একটি struct তখনই `==` বা map-এর Key হিসেবে ব্যবহারযোগ্য যখন তার **সবগুলো ফিল্ড**
// comparable হয়। যদি কোনো ফিল্ড `[]int`, `map`, বা `func` হয়, তবে `s1 == s2`
// কম্পাইল এরর দেবে! এক্ষেত্রে `reflect.DeepEqual` বা কাস্টম `Equal()` লিখতে হয়।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/11_Comparable_Structs.go
// ============================================================================

import "fmt"

type Point struct {
	X, Y int
}

func main() {
	p1 := Point{1, 2}
	p2 := Point{1, 2}
	fmt.Println("p1 == p2?", p1 == p2)

	// Comparable struct কে ম্যাপের key বানানো যায় (যেমন BFS visited[Point]!)
	gridVisited := map[Point]bool{p1: true}
	fmt.Println("p2 visited?", gridVisited[p2])
}
