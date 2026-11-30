//go:build ignore

package main

// ============================================================================
// বিষয়: Authorization (অধিকার যাচাই — আপনি কী করতে পারবেন?)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/02_Authorization.go
// ============================================================================

import "fmt"

type Principal struct {
	UserID string
	Role   string
}

func canDeleteOrder(p Principal, orderOwnerID string) bool {
	if p.Role == "admin" {
		return true
	}
	// Ownership check (BOLA / IDOR vulnerability ঠেকানো!)
	return p.UserID == orderOwnerID
}

func main() {
	alice := Principal{UserID: "u1", Role: "user"}
	admin := Principal{UserID: "u9", Role: "admin"}
	fmt.Println("Alice owns order u1?", canDeleteOrder(alice, "u1"))
	fmt.Println("Alice tries order u2?", canDeleteOrder(alice, "u2"))
	fmt.Println("Admin tries order u2?", canDeleteOrder(admin, "u2"))
}
