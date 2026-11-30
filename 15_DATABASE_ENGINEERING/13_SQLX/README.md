# SQLX (`github.com/jmoiron/sqlx`) — টাইপ-সেফ স্ট্রাক্ট ম্যাপিং

`sqlx` হলো Go-এর স্ট্যান্ডার্ড `database/sql`-এর ওপর হালকা এক্সটেনশন। কাঁচা `rows.Scan(&u.ID, &u.Name)` লেখার বদলে এটি `db:"column_name"` ট্যাগ দেখে সরাসরি স্ট্রাক্টে (`db.Select(&users, query)`) ম্যাপ করে!
```go
type User struct {
    ID    int64  `db:"id"`
    Email string `db:"email"`
}
var users []User
err := db.SelectContext(ctx, &users, "SELECT id, email FROM users WHERE active = $1", true)
```
টেস্ট রান: `go test -v ./15_DATABASE_ENGINEERING/13_SQLX`
