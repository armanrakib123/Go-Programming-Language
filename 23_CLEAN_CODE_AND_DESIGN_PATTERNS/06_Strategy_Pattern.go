//go:build ignore

package main

// ============================================================================
// বিষয়: Strategy Pattern (ইন্টারচেঞ্জেবল ডিসকাউন্ট/পেমেন্ট অ্যালগরিদম)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/06_Strategy_Pattern.go
// ============================================================================

import "fmt"

type DiscountStrategy interface {
	Apply(price float64) float64
}

type FlatDiscount struct{ Amount float64 }

func (f FlatDiscount) Apply(p float64) float64 { return max(0, p-f.Amount) }

type PercentDiscount struct{ Pct float64 }

func (d PercentDiscount) Apply(p float64) float64 { return p * (1 - d.Pct/100) }

func CheckoutTotal(price float64, s DiscountStrategy) float64 { return s.Apply(price) }

func main() {
	fmt.Println("Flat 100 off on 500:", CheckoutTotal(500, FlatDiscount{100}))
	fmt.Println("20% off on 500:", CheckoutTotal(500, PercentDiscount{20}))
}
