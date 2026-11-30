//go:build ignore

package main

// ============================================================================
// বিষয়: Request Validation (ফিল্ড-ভিত্তিক স্ট্রাকচার্ড ভ্যালিডেশন এরর)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 13_HTTP_AND_REST_API_DEVELOPMENT/07_Request_Validation.go
// ============================================================================

import (
	"fmt"
	"strings"
)

type SignupRequest struct {
	Email    string
	Password string
}

func (r SignupRequest) Validate() map[string]string {
	errs := make(map[string]string)
	if !strings.Contains(r.Email, "@") {
		errs["email"] = "বৈধ ইমেইল দিন"
	}
	if len(r.Password) < 8 {
		errs["password"] = "পাসওয়ার্ড কমপক্ষে ৮ অক্ষরের হতে হবে"
	}
	return errs
}

func main() {
	req := SignupRequest{Email: "bad", Password: "123"}
	fmt.Println("Validation Errors:", req.Validate())
}
