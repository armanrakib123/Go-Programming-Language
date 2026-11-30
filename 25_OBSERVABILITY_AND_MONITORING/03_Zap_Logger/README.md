# Uber Zap Logger (`go.uber.org/zap`)

অতি উচ্চ QPS-এ (`zero-allocation`) লগিংয়ের জন্য ইন্ডাস্ট্রি প্রিয় লাইব্রেরি (`zap.NewProduction()`, `logger.Info("ok", zap.String("id", id))`)।
Go 1.21+ এর পর নতুন প্রজেক্টে সাধারণত `log/slog` (বা `slog` + Zap handler) ব্যবহৃত হয়।
টেস্ট রান: `go test -v ./25_OBSERVABILITY_AND_MONITORING/03_Zap_Logger`
