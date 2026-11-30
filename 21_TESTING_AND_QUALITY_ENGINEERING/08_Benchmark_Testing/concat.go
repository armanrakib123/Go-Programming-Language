package benchtesting

import "strings"

func JoinPlus(parts []string) string {
	s := ""
	for _, p := range parts {
		s += p
	}
	return s
}

func JoinBuilder(parts []string) string {
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}
