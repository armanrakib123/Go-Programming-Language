package advunsafe

import "unsafe"

// BytesToStringZeroCopy read-only []byte থেকে অ্যালোকেশন ছাড়াই string বানায়।
func BytesToStringZeroCopy(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(unsafe.SliceData(b), len(b))
}
