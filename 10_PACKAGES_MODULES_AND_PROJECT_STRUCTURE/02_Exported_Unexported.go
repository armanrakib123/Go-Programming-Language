//go:build ignore

package main

// ============================================================================
// বিষয়: Exported vs Unexported Identifiers (প্যাকেজ ভিজিবিলিটি)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে প্রথম অক্ষর বড় (`Capital`) হলে Exported (পাবলিক API), আর ছোট
// (`lowercase`) হলে Unexported (কেবল ওই প্যাকেজের ভেতর ব্যবহারযোগ্য)।
// সতর্কতা: `encoding/json` কেবল Exported struct ফিল্ড serialize করে!
//
// (গ) রান করার কমান্ড:
// go run 10_PACKAGES_MODULES_AND_PROJECT_STRUCTURE/02_Exported_Unexported.go
// ============================================================================

import "fmt"

type ServiceAccount struct {
	PublicID  string // Exported
	secretKey string // Unexported inside package
}

func NewServiceAccount(id, secret string) *ServiceAccount {
	return &ServiceAccount{PublicID: id, secretKey: secret}
}

func (s *ServiceAccount) MaskedSecret() string {
	if len(s.secretKey) <= 4 {
		return "****"
	}
	return "****" + s.secretKey[len(s.secretKey)-4:]
}

func main() {
	acc := NewServiceAccount("svc-billing", "sk_live_987654321")
	fmt.Println("ID:", acc.PublicID, "| Masked:", acc.MaskedSecret())
}
