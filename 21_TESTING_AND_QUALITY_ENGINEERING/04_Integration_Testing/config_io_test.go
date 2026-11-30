package integrationtesting

import (
	"os"
	"testing"
)

func TestWriteTempConfig(t *testing.T) {
	dir := t.TempDir() // টেস্ট শেষে অটো ডিলিট হয়!
	p, err := WriteTempConfig(dir, "port=8080")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "port=8080" {
		t.Fatalf("got %q", b)
	}
}
