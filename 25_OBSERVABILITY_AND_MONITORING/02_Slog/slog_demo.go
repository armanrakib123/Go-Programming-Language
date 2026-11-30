package slogdemo

import (
	"bytes"
	"log/slog"
)

type SecretToken string

// LogValue পাসওয়ার্ড বা টোকেন লগে প্রিন্ট হওয়া থেকে বাঁচায়!
func (SecretToken) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}

func LogAuthAttempt(user string, tok SecretToken) string {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	logger.Info("auth_attempt", slog.String("user", user), slog.Any("token", tok))
	return buf.String()
}
