# Graceful Shutdown (`srv.Shutdown(ctx)` + Background Workers Drain)

SIGTERM এলে: ১) Readiness probe `503` দিন, ২) HTTP সার্ভার `Shutdown` করে চলমান রিকোয়েস্ট শেষ করুন, ৩) Kafka/Worker pool ও DB কানেকশন বন্ধ করুন।
