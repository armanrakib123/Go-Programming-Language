//go:build ignore

package main

// ============================================================================
// বিষয়: কনস্ট্যান্ট এবং `iota` এনাম প্যাটার্ন (Constants & iota)
// ============================================================================
// (ক) কী এবং কেন:
// `const` দিয়ে এমন মান ঘোষণা করা হয় যা compile-time-এ স্থির থাকে এবং runtime-এ
// পরিবর্তন করা যায় না। Go-তে আলাদা `enum` কীওয়ার্ড নেই; তার বদলে `const` ব্লকে
// `iota` ব্যবহার করে শক্তিশালী ও টাইপ-সেফ এনাম তৈরি করা হয়।
//
// (খ) কীভাবে কাজ করে:
// `iota` প্রতিটি `const` ব্লকে 0 থেকে শুরু হয় এবং ব্লকের প্রতিটি লাইনে স্বয়ংক্রিয়ভাবে
// 1 করে বাড়ে। এছাড়া Bitmask (flag permissions) তৈরি করতে `1 << iota` ব্যবহার করা হয়।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - **Untyped Constants:** `const pi = 3.14159` এর কোনো নির্দিষ্ট Go টাইপ নেই;
//   এটি high-precision arithmetic-এ অংশ নেয় এবং ব্যবহারের সময় `float32` বা
//   `float64`-এ রূপান্তরিত হয়।
// - **Enum Best Practice:** Type safety-র জন্য custom type (যেমন `type Role int`)
//   ব্যবহার করুন এবং `0` মানটি `RoleUnknown` রাখুন যাতে uninitialized zero value
//   ভুল করে `RoleAdmin` না হয়ে যায়!
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/05_Constants.go
// ============================================================================

import "fmt"

// Untyped constant (উচ্চ নির্ভুলতা বজায় রাখে)
const HighPrecisionPi = 3.14159265358979323846

// টাইপ-সেফ Enum প্যাটার্ন
type Role int

const (
	RoleUnknown Role = iota // 0 -> Safe zero value!
	RoleViewer              // 1
	RoleEditor              // 2
	RoleAdmin               // 3
)

// Bitmask Flags (`1 << iota`) — Linux permissions বা feature flags-এ ব্যবহৃত হয়
const (
	PermRead    = 1 << iota // 1 (001)
	PermWrite               // 2 (010)
	PermExecute             // 4 (100)
)

// Byte units গণনায় `iota` (Effective Go-এর ক্লাসিক উদাহরণ)
const (
	_  = iota             // 0 বাদ দেওয়া হলো blank identifier দিয়ে
	KB = 1 << (10 * iota) // 1 << 10 = 1024
	MB                    // 1 << 20 = 1048576
	GB                    // 1 << 30 = 1073741824
)

func (r Role) String() string {
	switch r {
	case RoleViewer:
		return "Viewer"
	case RoleEditor:
		return "Editor"
	case RoleAdmin:
		return "Admin"
	default:
		return "Unknown"
	}
}

func main() {
	var f32 float32 = HighPrecisionPi
	var f64 float64 = HighPrecisionPi
	fmt.Printf("Untyped Pi -> float32: %.7f, float64: %.15f\n", f32, f64)

	var current Role = RoleAdmin
	fmt.Printf("User Role: %s (numeric=%d)\n", current, current)

	// Bitmask পরীক্ষা
	userPerms := PermRead | PermWrite
	canWrite := (userPerms & PermWrite) != 0
	canExec := (userPerms & PermExecute) != 0
	fmt.Printf("Permissions: %03b | CanWrite=%v, CanExec=%v\n", userPerms, canWrite, canExec)

	fmt.Printf("1 KB = %d bytes, 1 MB = %d bytes, 1 GB = %d bytes\n", KB, MB, GB)
}
