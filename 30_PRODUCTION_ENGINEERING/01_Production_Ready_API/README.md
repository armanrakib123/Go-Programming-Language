# Production-Ready API (Timeout, Recovery, RequestID, Structured Error, Health)

একটি প্রোডাকশন HTTP API-তে কখনোই naked `http.ListenAndServe` দেবেন না—`ReadHeaderTimeout`, `MaxBytesReader`, Panic Recovery Middleware ও Health endpoints বাধ্যতামূলক!
টেস্ট রান: `go test -v ./30_PRODUCTION_ENGINEERING/01_Production_Ready_API`
