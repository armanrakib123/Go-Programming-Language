package codegen

import "fmt"

// GenerateEnumStringer enum কনস্ট্যান্ট থেকে Go String() মেথড কোড জেনারেট করে।
func GenerateEnumStringer(typeName string, values []string) string {
	out := fmt.Sprintf("func (v %s) String() string {\n\tswitch v {\n", typeName)
	for _, val := range values {
		out += fmt.Sprintf("\tcase %s:\n\t\treturn %q\n", val, val)
	}
	out += "\tdefault:\n\t\treturn \"unknown\"\n\t}\n}\n"
	return out
}
