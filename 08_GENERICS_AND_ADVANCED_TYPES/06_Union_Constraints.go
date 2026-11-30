//go:build ignore

package main

// ============================================================================
// বিষয়: Union Constraints (`|` এবং `~` underlying type tilde অপারেটর)
// ============================================================================
// (ক) কী এবং কেন:
// `int | float64` কেবল নির্দিষ্ট টাইপগুলো অনুমোদন করে। আর `~int` মানে হলো
// `int` এবং `type UserID int`-এর মতো সব defined type যাদের মূল টাইপ `int`!
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/06_Union_Constraints.go
// ============================================================================

import "fmt"

type Number interface {
	~int | ~int64 | ~float64
}

type Score int // underlying type হলো int

func Sum[T Number](vals []T) T {
	var total T
	for _, v := range vals {
		total += v
	}
	return total
}

func main() {
	fmt.Println("Int sum:", Sum([]int{1, 2, 3}))
	fmt.Println("Score sum (~int ছাড়া এটি কাজ করত না!):", Sum([]Score{10, 20, 30}))
	fmt.Println("Float sum:", Sum([]float64{1.5, 2.5}))
}
