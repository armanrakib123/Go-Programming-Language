//go:build ignore

package main

// ============================================================================
// বিষয়: `reflect` প্যাকেজ (Struct Fields পড়া ও Pointer দিয়ে মান বদলানো)
// ============================================================================
// (ক) কী এবং কেন:
// কোনো ভ্যালু reflection দিয়ে পরিবর্তন করতে চাইলে `reflect.ValueOf(&x).Elem()`
// ব্যবহার করতে হয়, নইলে `CanSet()` হবে `false` এবং প্রোগ্রাম panic করবে!
//
// (গ) রান করার কমান্ড:
// go run 08_GENERICS_AND_ADVANCED_TYPES/13_Reflect_Package.go
// ============================================================================

import (
	"fmt"
	"reflect"
)

type Config struct {
	Host string `env:"APP_HOST"`
	Port int    `env:"APP_PORT"`
}

func main() {
	cfg := Config{Host: "localhost", Port: 8080}
	v := reflect.ValueOf(&cfg).Elem()
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		fmt.Printf("%s = %v (env=%s)\n", t.Field(i).Name, v.Field(i).Interface(), t.Field(i).Tag.Get("env"))
	}

	// রানটাইমে পোর্টের মান পরিবর্তন
	if f := v.FieldByName("Port"); f.CanSet() {
		f.SetInt(9090)
	}
	fmt.Printf("Updated Config: %+v\n", cfg)
}
