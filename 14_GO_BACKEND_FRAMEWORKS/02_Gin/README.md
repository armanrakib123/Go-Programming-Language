# Gin Framework (`github.com/gin-gonic/gin`)

Gin হলো Go-এর সবচেয়ে জনপ্রিয় Radix-tree ভিত্তিক ওয়েব ফ্রেমওয়ার্ক (httprouter ইঞ্জিন)।

## আসল প্রজেক্টে ব্যবহার (Gin)
```go
// go get github.com/gin-gonic/gin
r := gin.Default()
r.GET("/users/:id", func(c *gin.Context) {
    c.JSON(200, gin.H{"id": c.Param("id")})
})
r.Run(":8080")
```

এই প্যাকেজের `router.go` তে Gin-এর `*Context` + Middleware `Next()` আর্কিটেকচার বিশুদ্ধ Go-তে দেখানো হয়েছে।
টেস্ট রান: `go test -v ./14_GO_BACKEND_FRAMEWORKS/02_Gin`
