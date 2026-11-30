package advreflect

import (
	"fmt"
	"reflect"
)

// ValidateRequired `required:"true"` ট্যাগওয়ালা কোনো string ফিল্ড খালি থাকলে error দেয়।
func ValidateRequired(s any) error {
	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Tag.Get("required") == "true" && v.Field(i).String() == "" {
			return fmt.Errorf("field %s is required", t.Field(i).Name)
		}
	}
	return nil
}
