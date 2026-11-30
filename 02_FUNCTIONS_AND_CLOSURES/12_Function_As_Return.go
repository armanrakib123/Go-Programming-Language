//go:build ignore

package main

// ============================================================================
// বিষয়: Function As Return (Factory & Middleware প্যাটার্নের ভিত্তি)
// ============================================================================
// (ক) কী এবং কেন:
// ফাংশন থেকে আরেকটি ফাংশন রিটার্ন করার ক্ষমতা থেকেই Go HTTP Middleware এবং
// Strategy ডেকোরেটর তৈরি হয়।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/12_Function_As_Return.go
// ============================================================================

import "fmt"

type Handler func(req string) string

func withLogging(next Handler) Handler {
	return func(req string) string {
		fmt.Println("[LOG] ইনকামিং রিকোয়েস্ট:", req)
		resp := next(req)
		fmt.Println("[LOG] আউটগোয়িং রেসপন্স:", resp)
		return resp
	}
}

func multiplier(factor int) func(int) int {
	return func(x int) int { return x * factor }
}

func main() {
	triple := multiplier(3)
	fmt.Println("3 * 9 =", triple(9))

	coreHandler := func(req string) string { return "200 OK: " + req }
	wrapped := withLogging(coreHandler)
	wrapped("/api/v1/health")
}
