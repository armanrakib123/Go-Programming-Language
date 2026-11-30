package slogdemo

import (
	"strings"
	"testing"
)

func TestSlogRedactsSecrets(t *testing.T) {
	out := LogAuthAttempt("tanim", SecretToken("my-real-secret"))
	if strings.Contains(out, "my-real-secret") || !strings.Contains(out, "[REDACTED]") {
		t.Fatalf("secret leaked in log: %s", out)
	}
}
