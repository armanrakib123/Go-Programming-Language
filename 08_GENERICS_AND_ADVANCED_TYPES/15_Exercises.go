//go:build ignore

package main

// ============================================================================
// বিষয়: Generics অনুশীলনী (Generic Result[T] — Rust-ধাঁচের Error Handling + Filter/Reduce)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/15_Exercises.go
// ============================================================================

import (
	"errors"
	"fmt"
)

type Result[T any] struct {
	Val T
	Err error
}

func Ok[T any](v T) Result[T]     { return Result[T]{Val: v} }
func Err[T any](e error) Result[T] { return Result[T]{Err: e} }

func Reduce[T, Acc any](items []T, init Acc, fn func(Acc, T) Acc) Acc {
	acc := init
	for _, it := range items {
		acc = fn(acc, it)
	}
	return acc
}

func main() {
	r1 := Ok(42)
	r2 := Err[int](errors.New("not found"))
	fmt.Println("r1:", r1, "r2:", r2)

	sum := Reduce([]int{1, 2, 3, 4, 5}, 0, func(acc, x int) int { return acc + x })
	fmt.Println("Reduce Sum:", sum)
}
