//go:build ignore

package main

// ============================================================================
// বিষয়: Custom Errors (`Unwrap() error` এবং `Is(target error) bool` মেথড)
// ============================================================================
// (ক) কী এবং কেন:
// কাস্টম error struct-এ `Unwrap() error` যোগ করলে সেটি Go-এর standard error chain-এ
// পুরোপুরি অংশগ্রহণ করে।
//
// (গ) রান করার কমান্ড:
// go run 07_ERROR_HANDLING/07_Custom_Errors.go
// ============================================================================

import (
	"errors"
	"fmt"
)

var ErrDB = errors.New("database failure")

type OpError struct {
	Op  string
	Err error
}

func (e *OpError) Error() string {
	return fmt.Sprintf("op=%s: %v", e.Op, e.Err)
}

func (e *OpError) Unwrap() error {
	return e.Err
}

func main() {
	err := &OpError{Op: "InsertOrder", Err: ErrDB}
	fmt.Println(err)
	fmt.Println("Unwrapped ErrDB?", errors.Is(err, ErrDB))
}
