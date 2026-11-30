//go:build ignore

package main

// ============================================================================
// বিষয়: Anonymous Functions (নামহীন ফাংশন ও IIFE)
// ============================================================================
// (ক) কী এবং কেন:
// যে ফাংশনের কোনো নাম থাকে না, সাধারণত তাৎক্ষণিক কাজ, `defer`, `go func()`, বা
// ছোট কলব্যাক হিসেবে ব্যবহৃত হয়, তাকে Anonymous Function বলে।
//
// (গ) রান করার কমান্ড:
// go run 02_FUNCTIONS_AND_CLOSURES/07_Anonymous_Functions.go
// ============================================================================

import "fmt"

func main() {
	// ১. ভ্যারিয়েবলে সংরক্ষণ
	square := func(x int) int {
		return x * x
	}
	fmt.Println("৭-এর বর্গ:", square(7))

	// ২. Immediately Invoked Function Expression (IIFE)
	greeting := func(lang string) string {
		return "স্বাগতম " + lang + "!"
	}("Golang")
	fmt.Println(greeting)
}
