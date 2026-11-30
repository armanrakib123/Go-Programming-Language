//go:build ignore

package main

// ============================================================================
// বিষয়: `fmt.Errorf` (ডাইনামিক কনটেক্সটসহ এরর তৈরি ও `%w` vs `%v`)
// ============================================================================
// (ক) কী এবং কেন:
// ডাইনামিক মান (যেমন userID, filename) যোগ করে এরর বানাতে `fmt.Errorf` ব্যবহৃত হয়।
//   - `%w` -> মূল error-কে wrap করে (পরে `errors.Is`/`errors.As` দিয়ে চেক করা যায়)
//   - `%v` -> কেবল টেক্সট কপি করে (মূল error-এর টাইপ লুকিয়ে রাখতে চাইলে `%v` ব্যবহার হয়)
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/03_Fmt_Errorf.go
// ============================================================================

import (
	"errors"
	"fmt"
)

var ErrDiskFull = errors.New("ডিস্ক পূর্ণ")

func saveFile(name string) error {
	return fmt.Errorf("ফাইল %q সেভ করা যায়নি: %w", name, ErrDiskFull)
}

func main() {
	err := saveFile("report.pdf")
	fmt.Println(err)
	fmt.Println("ErrDiskFull কি চেইনে আছে?", errors.Is(err, ErrDiskFull))
}
