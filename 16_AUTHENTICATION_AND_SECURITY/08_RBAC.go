//go:build ignore

package main

// ============================================================================
// বিষয়: RBAC (Role-Based Access Control — Role -> Permissions Mapping)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 16_AUTHENTICATION_AND_SECURITY/08_RBAC.go
// ============================================================================

import "fmt"

var rolePermissions = map[string]map[string]bool{
	"viewer": {"order:read": true},
	"editor": {"order:read": true, "order:write": true},
	"admin":  {"order:read": true, "order:write": true, "order:delete": true},
}

func HasPermission(role, perm string) bool {
	return rolePermissions[role][perm]
}

func main() {
	fmt.Println("viewer delete?", HasPermission("viewer", "order:delete"))
	fmt.Println("admin delete?", HasPermission("admin", "order:delete"))
}
