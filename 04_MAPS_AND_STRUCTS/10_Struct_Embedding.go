//go:build ignore

package main

// ============================================================================
// বিষয়: Struct Embedding (ফিল্ড ও মেথড প্রমোশন, Shadowing)
// ============================================================================
// (ক) কী এবং কেন:
// ফিল্ডের নাম ছাড়া শুধু টাইপ দিলে তা Embed হয়। এতে inner struct-এর ফিল্ড ও মেথড
// সরাসরি outer struct থেকে অ্যাক্সেস করা যায়। দুই embedded struct-এ একই নামের
// ফিল্ড থাকলে compiler ambiguity error দেয় (explicit path দিতে হয়)।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/10_Struct_Embedding.go
// ============================================================================

import "fmt"

type Timestamp struct {
	CreatedAt string
}

type Article struct {
	Timestamp // Embedded
	Title     string
}

func main() {
	art := Article{
		Timestamp: Timestamp{CreatedAt: "2026-11-28"},
		Title:     "Go Memory Model",
	}
	// art.Timestamp.CreatedAt এবং art.CreatedAt দুটোই বৈধ
	fmt.Println(art.Title, "|", art.CreatedAt)
}
