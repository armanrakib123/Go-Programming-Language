//go:build ignore

package main

// ============================================================================
// বিষয়: Call Stack (ফাংশন কল স্ট্যাক ও Go-এর ডায়নামিক গ্রোয়িং স্ট্যাক)
// ============================================================================
// (ক) কী এবং কেন:
// প্রতিটি goroutine মাত্র **2 KB** স্ট্যাক নিয়ে শুরু হয় (C/Java থ্রেডের ১-২ MB-এর
// বিপরীতে!) এবং প্রয়োজনে Go runtime স্বয়ংক্রিয়ভাবে স্ট্যাক বড় করে (contiguous stack copy)।
// `runtime/debug.Stack()` বা `runtime.Caller()` দিয়ে বর্তমান কল স্ট্যাক দেখা যায়।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/14_Call_Stack.go
// ============================================================================

import (
	"fmt"
	"runtime"
)

func level3() {
	fmt.Println("--- বর্তমান Call Stack ---")
	for skip := 0; skip < 5; skip++ {
		pc, file, line, ok := runtime.Caller(skip)
		if !ok {
			break
		}
		fn := runtime.FuncForPC(pc)
		fmt.Printf("#%d %s (%s:%d)\n", skip, fn.Name(), file, line)
	}
}

func level2() { level3() }
func level1() { level2() }

func main() {
	level1()
}
