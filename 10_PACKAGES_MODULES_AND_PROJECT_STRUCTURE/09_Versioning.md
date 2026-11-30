# Versioning ও Semantic Versioning (SemVer)

Go মডিউল কঠোরভাবে `vMAJOR.MINOR.PATCH` মেনে চলে:
- **PATCH (`v1.2.3 -> v1.2.4`):** Backward-compatible bug fixes।
- **MINOR (`v1.2.0 -> v1.3.0`):** Backward-compatible নতুন ফিচার।
- **MAJOR (`v1.x.x -> v2.0.0`):** Breaking API পরিবর্তন।

**Pre-1.0 (`v0.x.x`):** অস্থিতিশীল API; প্রতিটি মাইনর ভার্সনে breaking change আসতে পারে।
রিপোজিটরি রিলিজ করতে Git tag দিন: `git tag v1.0.0 && git push origin v1.0.0`।
