//go:build ignore

package main

// ============================================================================
// বিষয়: Interface Nil Pitfalls (Go-এর সবচেয়ে বিখ্যাত ইন্টারভিউ ট্র্যাপ!)
// ============================================================================
// (ক) কী এবং কেন:
// Go-তে প্রতিটি interface ভ্যালু ভেতরে ভেতরে একটি 2-word struct (itable/type, data):
//   - `(type=nil, data=nil)`  => কেবল তখনই `iface == nil` সত্য (`true`) হয়!
//   - `(type=*MyErr, data=nil)` => একে বলে "typed nil"। এক্ষেত্রে `iface == nil` মিথ্যা (`false`)!
//
// (খ) FAANG ইন্টারভিউ টিপস:
// - কাস্টম এরর টাইপ ফাংশন থেকে রিটার্ন করলে কখনো concrete pointer (`var err *MyError = nil`)
//   রিটার্ন করবেন না; রিটার্ন টাইপ `error` হলে সরাসরি `return nil` লিখুন!
//
// (গ) রান করার কমান্ড:
// go run 06_METHODS_INTERFACES_AND_OOP/11_Interface_Nil_Pitfalls.go
// ============================================================================

import "fmt"

type MyError struct {
	Msg string
}

func (e *MyError) Error() string {
	if e == nil {
		return "<nil MyError>"
	}
	return e.Msg
}

// ভুল পদ্ধতি: *MyError nil হলেও error interface-এ বসলে type=*MyError থাকে!
func buggyCheck(fail bool) error {
	var err *MyError // nil pointer
	if fail {
		err = &MyError{Msg: "ডেটাবেস পাওয়া যায়নি"}
	}
	return err // বিপদ! fail=false হলেও return-এ (type=*MyError, val=nil) যাবে
}

// সঠিক পদ্ধতি: এরর না থাকলে স্পষ্টভাবে `nil` রিটার্ন করুন
func safeCheck(fail bool) error {
	if fail {
		return &MyError{Msg: "ডেটাবেস পাওয়া যায়নি"}
	}
	return nil // (type=nil, val=nil)
}

func main() {
	e1 := buggyCheck(false)
	fmt.Printf("buggyCheck(false): err=%v, err==nil? %v (টাইপ: %T)\n", e1, e1 == nil, e1)

	e2 := safeCheck(false)
	fmt.Printf("safeCheck(false):  err=%v, err==nil? %v (টাইপ: %T)\n", e2, e2 == nil, e2)
}
