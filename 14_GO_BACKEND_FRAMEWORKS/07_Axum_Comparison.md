# Go (`net/http`, Gin, Chi) বনাম Rust (`Axum`) — ব্যাকএন্ড তুলনা

যেহেতু আপনি Go-এর পাশাপাশি ভবিষ্যতে Rust-ও ভালোভাবে শিখতে চান, Go-এর সাথে Rust-এর জনপ্রিয়তম **Axum** (Tokio + Tower + Hyper) ফ্রেমওয়ার্কের মিল-অমিল নিচে দেওয়া হলো:

| বৈশিষ্ট্য | Go (`net/http` / Chi / Gin) | Rust (`Axum` on `Tokio`) |
| :--- | :--- | :--- |
| Concurrency Runtime | Built-in Goroutine Scheduler | `Tokio` async/await (`Future` polling) |
| Middleware Model | `func(http.Handler) http.Handler` | `tower::Layer` & `tower::Service` |
| State Sharing | Closure বা Struct + `sync.RWMutex` | `State(Arc<AppState>)` Extractor |
| JSON Extract/Return | `json.NewDecoder(r.Body).Decode(&dto)` | `Json(payload): Json<CreateDto>` (Serde) |
| Error Handling | `(T, error)` রিটার্ন করে explicit হ্যান্ডেল | `Result<Json<T>, AppError>` (`IntoResponse` trait) |
| Learning / Delivery Speed | অত্যন্ত দ্রুত (ঘণ্টায় প্রোডাকশন API) | কম্পাইল টাইম বেশি, তবে শূন্য-GC ও মেমরি সেফটি |

**পরামর্শ:** Go-তে আপনি `Handler -> Service -> Repository` এবং `Middleware` প্যাটার্ন ভালোভাবে আয়ত্ত করলে, Rust-এর Axum-এ কেবল সিনট্যাক্স ও `Arc`/`Result` ম্যাপ করলেই চলবে!
