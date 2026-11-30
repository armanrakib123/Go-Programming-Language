# Echo Framework (`github.com/labstack/echo/v4`)

Echo তার পরিষ্কার API এবং হ্যান্ডলার থেকে **`error` রিটার্ন করার** ডিজাইনের জন্য বিখ্যাত!
```go
// go get github.com/labstack/echo/v4
e := echo.New()
e.GET("/hello", func(c echo.Context) error {
    return c.JSON(http.StatusOK, map[string]string{"msg": "hello"})
})
```
Gin-এ `c.JSON` return করে না, কিন্তু Echo-তে `return c.JSON(...)` করা যায়—ফলে centralized `HTTPErrorHandler` দিয়ে সব error এক জায়গায় হ্যান্ডেল করা সহজ হয়!
টেস্ট রান: `go test -v ./14_GO_BACKEND_FRAMEWORKS/03_Echo`
