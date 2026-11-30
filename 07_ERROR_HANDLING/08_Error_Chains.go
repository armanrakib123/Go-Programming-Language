//go:build ignore

package main

// ============================================================================
// বিষয়: Error Chains (লেয়ার বাই লেয়ার কনটেক্সট বিল্ডিং ও ডিবাগিং)
// ============================================================================
// (ক) কী এবং কেন:
// রিটার্ন পাথে অতিরঞ্জিত `"failed to ..."` পুনরাবৃত্তি না করে সংক্ষিপ্ত কনটেক্সট দিন:
// `"order repo: get by id 42: sql: no rows in result set"`।
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/08_Error_Chains.go
// ============================================================================

import (
	"errors"
	"fmt"
)

func repoLayer() error    { return errors.New("record not found") }
func serviceLayer() error { return fmt.Errorf("fetch user #99: %w", repoLayer()) }
func handlerLayer() error { return fmt.Errorf("GET /users/99: %w", serviceLayer()) }

func main() {
	err := handlerLayer()
	fmt.Println("Full chain:", err)
	for cur := err; cur != nil; cur = errors.Unwrap(cur) {
		fmt.Println(" -> layer:", cur)
	}
}
