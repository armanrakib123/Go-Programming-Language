//go:build ignore

package main

// ============================================================================
// বিষয়: Composition Over Inheritance (Struct Embedding ও ডেলিগেশন)
// ============================================================================
// (ক) কী এবং কেন:
// Go ক্লাস বা ইনহেরিট্যান্স (`extends`) সাপোর্ট করে না, কারণ গভীর inheritance hierarchy
// কোডকে ভঙ্গুর (fragile base class problem) করে তোলে। Go-তে **Composition**
// (Struct Embedding + Interfaces) ব্যবহার করা হয়।
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - Embedding হলো "has-a" (delegation), "is-a" (subtyping) নয়!
// - Embedded struct-এর মেথড promoted হলেও মেথডের receiver থাকে ওই inner
//   struct-টিই, outer struct নয়।
//
// (গ) রান করার কমান্ড:
// go run 06_METHODS_INTERFACES_AND_OOP/14_Composition_Over_Inheritance.go
// ============================================================================

import (
	"fmt"
	"time"
)

type AuditInfo struct {
	CreatedAt time.Time
	CreatedBy string
}

func (a AuditInfo) AuditSummary() string {
	return fmt.Sprintf("CreatedBy=%s at %s", a.CreatedBy, a.CreatedAt.Format("15:04:05"))
}

type Logger struct{}

func (Logger) Info(msg string) {
	fmt.Println("[INFO]", msg)
}

// Service এ AuditInfo ও Logger embed করা হয়েছে
type OrderService struct {
	AuditInfo
	Logger
	ServiceName string
}

func main() {
	svc := OrderService{
		AuditInfo:   AuditInfo{CreatedAt: time.Now(), CreatedBy: "admin"},
		ServiceName: "OrderCheckout",
	}

	// Promoted method সরাসরি কল করা যায়
	svc.Info("সার্ভিস চালু হয়েছে: " + svc.ServiceName)
	fmt.Println("অডিট:", svc.AuditSummary())
}
