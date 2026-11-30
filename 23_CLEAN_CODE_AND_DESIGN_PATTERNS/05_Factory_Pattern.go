//go:build ignore

package main

// ============================================================================
// বিষয়: Factory Pattern (ইন্টারফেস রিটার্ন করে রানটাইমে ইমপ্লিমেন্টেশন বাছাই)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/05_Factory_Pattern.go
// ============================================================================

import (
	"fmt"
	"strings"
)

type Storage interface{ Save(name string) string }
type S3Storage struct{}
type LocalStorage struct{}

func (S3Storage) Save(n string) string    { return "s3://bucket/" + n }
func (LocalStorage) Save(n string) string { return "/tmp/uploads/" + n }

func NewStorage(env string) Storage {
	if strings.EqualFold(env, "prod") {
		return S3Storage{}
	}
	return LocalStorage{}
}

func main() {
	fmt.Println("Dev:", NewStorage("dev").Save("avatar.png"))
	fmt.Println("Prod:", NewStorage("prod").Save("avatar.png"))
}
