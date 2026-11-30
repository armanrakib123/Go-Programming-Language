package fiberstyle

import (
	"net/http"
	"strings"
)

// CloneString প্রদর্শন করে কীভাবে zero-alloc বাফার থেকে নিরাপদে স্ট্রিং কপি করা হয়।
func CloneString(s string) string {
	return strings.Clone(s)
}

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"framework":"fiber-pattern","ok":true}`))
}
