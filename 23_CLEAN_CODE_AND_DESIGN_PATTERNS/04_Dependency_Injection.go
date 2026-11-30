//go:build ignore

package main

// ============================================================================
// বিষয়: Dependency Injection (Constructor Injection — কোনো জটিল DI ফ্রেমওয়ার্ক ছাড়াই)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/04_Dependency_Injection.go
// ============================================================================

import "fmt"

type Clock interface{ Now() string }
type RealClock struct{}

func (RealClock) Now() string { return "2026-11-28T00:00:00Z" }

type AuditService struct{ clock Clock }

func NewAuditService(c Clock) *AuditService { return &AuditService{clock: c} }
func (s *AuditService) Log(action string)   { fmt.Printf("[%s] %s\n", s.clock.Now(), action) }

func main() {
	svc := NewAuditService(RealClock{})
	svc.Log("USER_LOGIN")
}
