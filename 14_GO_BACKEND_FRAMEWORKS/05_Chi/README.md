# Chi Router (`github.com/go-chi/chi/v5`)

Chi হলো ১০০% `net/http` কম্প্যাটিবল, হালকা ও composable রাউটার। জায়ান্ট প্রোডাকশন সিস্টেমে (Cloudflare, Uber-ধাঁচের আর্কিটেকচারে) Chi খুব জনপ্রিয় কারণ এটি স্ট্যান্ডার্ড `http.Handler` ভাঙে না।
```go
r := chi.NewRouter()
r.Use(middleware.Logger)
r.Route("/v1/orders", func(r chi.Router) {
    r.Get("/{id}", getOrder)
})
```
টেস্ট রান: `go test -v ./14_GO_BACKEND_FRAMEWORKS/05_Chi`
