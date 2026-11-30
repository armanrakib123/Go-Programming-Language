# Test Strategy — Testing Pyramid (Google SWE Guidelines)

```text
        /\        E2E Tests (৫-১০%): ধীর, পুরো ফ্লো যাচাই
       /  \
      /----\      Integration Tests (২০%): আসল DB / HTTP / Contract যাচাই
     /------\
    /--------\    Unit Tests (৭০%): মিলিসেকেন্ডে চলে, Deterministic, Pure Logic
```

1. **Test Isolation:** টেস্ট কখনো বাহ্যিক ইন্টারনেট বা একে অপরের অর্ডারের ওপর নির্ভর করবে না।
2. **No Flaky Tests:** `time.Sleep`-এর বদলে চ্যানেল/সিঙ্ক ও `t.Cleanup` ব্যবহার করুন।
3. **Hermetic Builds:** সব টেস্ট `go test ./...` দিয়ে লোকালি ও CI-তে একইভাবে পাস করবে।
