# Clean Architecture (Uncle Bob — Dependency Rule)

**মূল নিয়ম:** সোর্স কোডের ডিপেন্ডেন্সি কেবল **ভেতরের দিকে** নির্দেশ করবে:
`Frameworks & Drivers (HTTP/DB)` -> `Interface Adapters (Handlers/Repos)` -> `Use Cases (Services)` -> `Entities (Domain)`।
- Entities কখনোই জানে না JSON ট্যাগ বা SQL টেবিল কেমন!
- Go-তে প্রজেক্ট `32_PROJECT_02_PRODUCTION_REST_API`-তে এর পূর্ণাঙ্গ বাস্তবায়ন দেখুন।
