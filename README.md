# GO FAANG Software Engineering — সম্পূর্ণ বাংলা রোডম্যাপ ও কোড হ্যান্ডবুক

> **লক্ষ্য:** শূন্য থেকে Google / FAANG-লেভেল Software Engineer (Go Backend, Distributed Systems, System Design, DSA & Competitive Programming, Production Projects) হওয়ার সম্পূর্ণ এবং প্র্যাকটিক্যাল গাইড।

---

## এই রিপোজিটরি কীভাবে সাজানো হয়েছে?

এই প্রজেক্টে মোট **৪০টি মডিউল (`00` থেকে `39`)** রয়েছে। প্রতিটি `.go` এবং `.md` ফাইলে **সহজ ও গভীর বাংলা ব্যাখ্যা**, Google/FAANG ইন্টারভিউ টিপস, Time/Space Complexity এবং রানযোগ্য Go কোড দেওয়া হয়েছে।

### ১. কোর Go ল্যাঙ্গুয়েজ ও ফাউন্ডেশন (`00` – `10`)
- `00_ENVIRONMENT_AND_SETUP` — Go ইন্সটলেশন, `GOPATH`, `GOROOT`, `go.mod`, `go.work`, Toolchain, Git/GitHub।
- `01_GO_FUNDAMENTALS` — Hello World থেকে শুরু করে Variables, Types, Loops, `defer`, `panic`, `recover`।
- `02_FUNCTIONS_AND_CLOSURES` — Functions, Multiple/Named returns, Closures, Recursion, Higher-order functions।
- `03_ARRAYS_SLICES_AND_STRINGS` — Slice internals (pointer, len, cap), UTF-8, Runes, `strings.Builder`, Memory।
- `04_MAPS_AND_STRUCTS` — Hash map internals, Struct embedding, JSON tags, Memory alignment।
- `05_POINTERS_AND_MEMORY` — Pointers, Stack vs Heap, Escape analysis, Garbage Collector internals (Rust/Systems মানসিকতা তৈরির ভিত্তি)।
- `06_METHODS_INTERFACES_AND_OOP` — Value vs Pointer receiver, Implicit interfaces, Nil interface pitfalls, Composition।
- `07_ERROR_HANDLING` — `errors.Is`, `errors.As`, Error wrapping, Sentinel & Custom errors।
- `08_GENERICS_AND_ADVANCED_TYPES` — Type parameters, Constraints, Generic Stack/Queue/Tree, Reflection।
- `09_COLLECTIONS_AND_STANDARD_LIBRARY` — `sort`, `slices`, `maps`, `container/heap`, `time`, `regexp`, `json`, `csv`।
- `10_PACKAGES_MODULES_AND_PROJECT_STRUCTURE` — Package design, `internal/`, Semantic versioning, Build tags।

### ২. Concurrency, Networking, Backend ও Distributed Systems (`11` – `19`)
- `11_CONCURRENCY_AND_PARALLELISM` — Goroutines, Channels, `select`, `sync.Mutex`, Worker pool, Pipeline, Context, Leak prevention।
- `12_ASYNC_AND_NETWORK_PROGRAMMING` — TCP/UDP, HTTP Client/Server, WebSockets, TLS, Connection pooling, Timeouts।
- `13_HTTP_AND_REST_API_DEVELOPMENT` — REST, Validation, Middleware, CORS, Pagination, Rate limiting, Idempotency।
- `14_GO_BACKEND_FRAMEWORKS` — Standard Library `net/http`, Gin, Echo, Fiber, Chi, Gorilla এবং Benchmarks।
- `15_DATABASE_ENGINEERING` — SQL, PostgreSQL, MySQL, SQLite, Pooling, ACID, Isolation levels, Indexing, SQLX/GORM/SQLC, Redis/MongoDB।
- `16_AUTHENTICATION_AND_SECURITY` — Bcrypt, JWT, OAuth2, OIDC, RBAC, CSRF, XSS, SQL Injection।
- `17_MICROSERVICES_ARCHITECTURE` — gRPC, Protobuf, Kafka, RabbitMQ, CQRS, Saga, Outbox, Circuit Breaker, Retry/Backoff।
- `18_DISTRIBUTED_SYSTEMS` — CAP Theorem, Consistency models, Consistent Hashing, Distributed Lock, Raft Consensus।
- `19_SYSTEM_DESIGN` — Scalability, Load Balancing, Caching, CDN, Sharding, Backpressure, FAANG Case Studies।

### ৩. DSA, Testing, Low-Level Design & Production Engineering (`20` – `30`)
- `20_DATA_STRUCTURES_AND_ALGORITHMS` — ৩০টি DSA টপিকে সম্পূর্ণ Go কোড, Complexity ও টেস্ট।
- `21_TESTING_AND_QUALITY_ENGINEERING` — Table-driven tests, Mocking, Benchmarks, Fuzzing, Race detector।
- `22_DEBUGGING_AND_PROFILING` — `go vet`, `golangci-lint`, Delve, `pprof`, Execution tracer।
- `23_CLEAN_CODE_AND_DESIGN_PATTERNS` — SOLID, DI, Factory, Strategy, Repository, Options pattern, Clean Architecture, DDD।
- `24_CLOUD_NATIVE_AND_DEVOPS` — Linux, Docker, Kubernetes, Helm, CI/CD, AWS/GCP/Azure, Terraform।
- `25_OBSERVABILITY_AND_MONITORING` — `slog`, Zap, OpenTelemetry, Prometheus, Grafana, Health checks।
- `26_PERFORMANCE_AND_OPTIMIZATION` — Go Runtime, GMP Scheduler, GC tuning, Zero-copy, Allocation optimization।
- `27_ADVANCED_GO` — `unsafe`, Compiler internals, Go Assembly, CGO, `go:generate`।
- `28_GO_INTERVIEW_PREPARATION` — টপিক-ভিত্তিক FAANG ইন্টারভিউ প্রশ্নোত্তর ও Mock Interviews।
- `29_LOW_LEVEL_SYSTEM_DESIGN` — Parking Lot, Elevator, LRU Cache, Rate Limiter, Logger, Task Scheduler, Notification System।
- `30_PRODUCTION_ENGINEERING` — Graceful shutdown, Feature flags, SLO/SLI/SLA, Incident management।

### ৪. ৬টি পূর্ণাঙ্গ প্রোডাকশন প্রজেক্ট (`31` – `36`)
- `31_PROJECT_01_CLI_TASK_MANAGER` — ফাইল-পার্সিস্টেড CLI Task Manager।
- `32_PROJECT_02_PRODUCTION_REST_API` — Clean Architecture ভিত্তিক Production REST API।
- `33_PROJECT_03_REAL_TIME_CHAT` — WebSocket/Hub ভিত্তিক Real-time Chat Server।
- `34_PROJECT_04_DISTRIBUTED_JOB_QUEUE` — Worker Pool, Retry ও Scheduler সহ Distributed Job Queue।
- `35_PROJECT_05_DISTRIBUTED_CACHE` — Sharding (Consistent Hashing), LRU Eviction ও Replication সহ Distributed Cache।
- `36_PROJECT_06_MICROSERVICES_ECOMMERCE` — API Gateway, User, Product, Order, Payment, Notification সার্ভিস সহ E-Commerce আর্কিটেকচার।

### ৫. FAANG Coding Interviews, Best Practices ও Career (`37` – `39`)
- `37_GOOGLE_FAANG_CODING_INTERVIEWS` — Google, Amazon, Meta, Microsoft, Apple ট্যাগড প্রবলেম ও টেমপ্লেট।
- `38_ENGINEERING_BEST_PRACTICES` — Effective Go, Code Review, Style Guide, Security ও API Guidelines।
- `39_CAREER_AND_INTERVIEW` — Resume, GitHub Portfolio, STAR Method, Behavioral ও Job Strategy।

---

## কীভাবে কোড রান ও টেস্ট করবেন?

### ১. সিঙ্গেল লেসন ফাইল রান করা (`00` – `13`, `16`, `23` ইত্যাদি)
একই ফোল্ডারে একাধিক স্বাধীন `package main` ফাইল থাকায় প্রতিটিতে `//go:build ignore` ট্যাগ ব্যবহার করা হয়েছে। সরাসরি যেকোনো ফাইল রান করুন:
```bash
go run 01_GO_FUNDAMENTALS/01_Hello_World.go
go run 11_CONCURRENCY_AND_PARALLELISM/20_Worker_Pool.go
```

### ২. DSA, LLD এবং প্রজেক্ট টেস্ট রান করা
```bash
go test ./...
```

### ৩. প্রজেক্টগুলো আলাদাভাবে রান করা
প্রতিটি প্রজেক্ট ফোল্ডারের ভেতরে `README.md` এ রান করার সম্পূর্ণ কমান্ড দেওয়া আছে:
```bash
cd 31_PROJECT_01_CLI_TASK_MANAGER
go test ./...
go run ./cmd/taskcli
```
