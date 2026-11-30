//go:build ignore

package main

// ============================================================================
// বিষয়: Struct Tags (`reflect` দিয়ে রানটাইম মেটাডেটা পড়া)
// ============================================================================
// (ক) কী এবং কেন:
// Struct ফিল্ডের পাশে backtick (`` `...` ``) দিয়ে লেখা স্ট্রিং হলো Struct Tag।
// JSON, SQL/ORM, এবং Validation ফ্রেমওয়ার্ক রানটাইমে `reflect` দিয়ে এই ট্যাগ পড়ে।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/13_Tags.go
// ============================================================================

import (
	"fmt"
	"reflect"
)

type CreateUserReq struct {
	Email string `json:"email" validate:"required,email"`
	Age   int    `json:"age" validate:"min=18"`
}

func main() {
	t := reflect.TypeOf(CreateUserReq{})
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		fmt.Printf("Field=%s | json=%q | validate=%q\n",
			f.Name, f.Tag.Get("json"), f.Tag.Get("validate"))
	}
}
