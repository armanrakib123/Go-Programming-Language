//go:build ignore

package main

// ============================================================================
// বিষয়: JSON Struct Tags (`omitempty`, `omitzero`, `-`, কাস্টম নাম)
// ============================================================================
// (ক) কী এবং কেন:
// প্রোডাকশন REST API-তে:
//   - `json:"user_name"`   -> snake_case কী নাম
//   - `json:"password,omitempty"` বা `json:"-"` (`-` দিলে পাসওয়ার্ড কখনোই JSON-এ যাবে না!)
//   - আনএক্সপোর্টেড ফিল্ড (`lowercase`) JSON প্যাকেজ কখনোই serialize করে না।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/14_JSON_Struct_Tags.go
// ============================================================================

import (
	"encoding/json"
	"fmt"
)

type UserDTO struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Bio      string `json:"bio,omitempty"`
	Password string `json:"-"` // কখনোই আউটপুটে আসবে না
}

func main() {
	u := UserDTO{ID: 7, Username: "tanim_dev", Password: "super-secret-password"}
	data, _ := json.MarshalIndent(u, "", "  ")
	fmt.Println(string(data))
}
