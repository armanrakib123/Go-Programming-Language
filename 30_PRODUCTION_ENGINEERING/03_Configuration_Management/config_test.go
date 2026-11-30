package configmgmt

import "testing"

func TestLoadFromLookup(t *testing.T) {
	if _, err := LoadFromLookup(func(string) string { return "" }); err == nil {
		t.Fatal("expected error when DATABASE_URL is missing")
	}
	cfg, err := LoadFromLookup(func(k string) string {
		if k == "DATABASE_URL" {
			return "postgres://localhost/db"
		}
		return ""
	})
	if err != nil || cfg.Port != "8080" {
		t.Fatalf("unexpected: %+v %v", cfg, err)
	}
}
