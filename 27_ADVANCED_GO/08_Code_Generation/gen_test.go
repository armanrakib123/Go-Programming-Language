package codegen

import (
	"strings"
	"testing"
)

func TestGenerateEnumStringer(t *testing.T) {
	code := GenerateEnumStringer("Status", []string{"Open", "Closed"})
	if !strings.Contains(code, `case Open:`) || !strings.Contains(code, `return "Closed"`) {
		t.Fatalf("unexpected generated code:\n%s", code)
	}
}
