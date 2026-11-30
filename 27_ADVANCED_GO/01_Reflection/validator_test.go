package advreflect

import "testing"

func TestValidateRequired(t *testing.T) {
	type Req struct {
		Email string `required:"true"`
	}
	if err := ValidateRequired(Req{}); err == nil {
		t.Fatal("expected required error")
	}
	if err := ValidateRequired(Req{Email: "a@b.com"}); err != nil {
		t.Fatal(err)
	}
}
