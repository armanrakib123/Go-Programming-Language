//go:build ignore

package main

// ============================================================================
// বিষয়: Module Initialization (প্যাকেজ `init()` অর্ডার ও Dependency Graph)
// ============================================================================
// (ক) কী এবং কেন:
// Go প্রোগ্রাম শুরু হওয়ার ধাপ:
//   ১. ইম্পোর্ট করা প্যাকেজগুলোর ভ্যারিয়েবল ও `init()` চলে (গভীরতম ডিপেন্ডেন্সি আগে)।
//   ২. তারপর বর্তমান প্যাকেজের package-level variables ইনিশিয়ালাইজ হয়।
//   ৩. এরপর বর্তমান প্যাকেজের `init()` (একাধিক থাকলে সোর্স অর্ডারে)।
//   ৪. সবশেষে `main()` চলে।
//
// (গ) রান করার কমান্ড:
// go run 10_PACKAGES_MODULES_AND_PROJECT_STRUCTURE/03_Module_Initialization.go
// ============================================================================

import "fmt"

var configReady = func() bool {
	fmt.Println("1. Package-level variable initialized")
	return true
}()

func init() {
	fmt.Println("2. First init() executed, configReady =", configReady)
}

func init() {
	fmt.Println("3. Second init() executed")
}

func main() {
	fmt.Println("4. main() started")
}
