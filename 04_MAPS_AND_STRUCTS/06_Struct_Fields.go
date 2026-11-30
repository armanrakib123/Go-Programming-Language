//go:build ignore

package main

// ============================================================================
// বিষয়: Struct Fields (অ্যাক্সেস, আপডেট ও Exported/Unexported ফিল্ড)
// ============================================================================
// (ক) কী এবং কেন:
// ডট অপারেটর (`.`) দিয়ে ফিল্ড পড়া ও পরিবর্তন করা যায়। Struct পয়েন্টারেও
// Go স্বয়ংক্রিয়ভাবে dereference করে (`p.Name` মানে `(*p).Name`)!
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/06_Struct_Fields.go
// ============================================================================

import "fmt"

type ServerConfig struct {
	Host    string
	Port    int
	Enabled bool
}

func main() {
	cfg := &ServerConfig{Host: "localhost", Port: 8080}
	cfg.Enabled = true // (*cfg).Enabled লেখা লাগে না

	fmt.Printf("Host=%s Port=%d Enabled=%v\n", cfg.Host, cfg.Port, cfg.Enabled)
}
