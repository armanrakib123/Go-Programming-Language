//go:build ignore

package main

// ============================================================================
// বিষয়: Go ইমপোর্ট প্যাটার্ন (Imports, Aliases, Blank & Dot Imports)
// ============================================================================
// (ক) কী এবং কেন:
// `import` স্টেটমেন্ট দিয়ে Standard Library বা তৃতীয় পক্ষের প্যাকেজ কোডে আনা হয়।
// Go কম্পাইলার অব্যবহৃত import (`unused import`) সরাসরি compile error হিসেবে
// ধরে — যাতে কোড সবসময় পরিষ্কার থাকে এবং compile time নষ্ট না হয়।
//
// (খ) কীভাবে কাজ করে:
// ১. Factored import: `import ( ... )` ব্যবহার করে একাধিক প্যাকেজ সুন্দরভাবে গোছানো।
// ২. Import alias: `m "math"` — দুটি প্যাকেজের নাম এক হলে conflict এড়াতে ব্যবহৃত হয়।
// ৩. Blank identifier (`_`): শুধু প্যাকেজের `init()` চালানোর জন্য (যেমন database driver)।
//
// (গ) FAANG ইন্টারভিউ টিপস:
// - Dot import (`import . "fmt"`) প্রোডাকশন কোডে *কখনোই* ব্যবহার করবেন না (শুধু কিছু
//   টেস্ট ফ্রেমওয়ার্কে দেখা যায়), কারণ এতে কোন ফাংশন কোন প্যাকেজের তা বোঝা কঠিন হয়।
// - Circular import (প্যাকেজ A -> B এবং B -> A) Go-তে সম্পূর্ণ নিষিদ্ধ (compile error)!
//   এটি dependency graph-কে acyclic (DAG) রাখে এবং build সুপার ফাস্ট করে।
//
// (ঘ) রান করার কমান্ড:
// go run 01_GO_FUNDAMENTALS/03_Imports.go
// ============================================================================

import (
	"fmt"
	m "math"            // প্যাকেজ alias: এখন `math`-এর বদলে `m` ব্যবহার করা যাবে
	_ "embed"           // Blank import: শুধু side-effect বা init()-এর জন্য (unused error দেয় না)
	"strings"
)

func main() {
	// alias `m` ব্যবহার
	root := m.Sqrt(144)
	fmt.Printf("144-এর বর্গমূল (alias `m` দিয়ে): %.0f\n", root)

	// strings প্যাকেজ ব্যবহার
	title := strings.ToUpper("go imports mastery")
	fmt.Printf("Uppercase: %s\n", title)

	fmt.Println("\nমনে রাখবেন: Go-তে unused import থাকলে কোড কম্পাইল হবে না!")
}
