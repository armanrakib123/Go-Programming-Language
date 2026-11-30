//go:build ignore

package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"time"
)

/*
===============================================================================
বিষয়: Go database/sql দিয়ে ডাটাবেজ কানেকশন (`Database Connection`)
===============================================================================
(ক) কী এবং কেন:
Go-এর `database/sql` একটি অ্যাবস্ট্রাক্ট ইন্টারফেস দেয়, যা কোনো নির্দিষ্ট ডাটাবেজের ওপর নির্ভরশীল নয়।
`*sql.DB` কোনো একক কানেকশন নয়—এটি একটি কানেকশন পুল ম্যানেজার (thread-safe)।
প্রোডাকশনে কখনোই প্রতি রিকোয়েস্টে `sql.Open` কল করা উচিত নয়; পুরো সার্ভিসে একবার `sql.Open` করে
`db.PingContext` দিয়ে হেলথ চেক করে নেওয়া হয়।

(খ) অফলাইন সিমুলেশন:
যেহেতু আমাদের কোডটি ইন্টারনেট ছাড়া স্ট্যান্ডার্ড লাইব্রেরিতে রান হবে, তাই নিচে আমরা একটি মিনিমাল
ইন-মেমরি `database/sql/driver` স্টাব (`memDriver`) তৈরি করেছি যাতে সম্পূর্ণ কোড কম্পাইল ও রান হয়।

(গ) FAANG ইন্টারভিউ টিপ:
1. `sql.Open` সাথে সাথে নেটওয়ার্ক কানেকশন খোলে না (Lazy)! আসল কানেকশন যাচাই করতে `db.PingContext(ctx)` কল করতে হয়।
2. সবসময় `QueryContext` / `ExecContext` ব্যবহার করুন যাতে টাইমআউট বা ক্লায়েন্ট ক্যানসেলেশনে কুয়েরি থামে।
3. `*sql.Rows` ব্যবহারের পর অবশ্যই `defer rows.Close()` এবং `rows.Err()` চেক করুন।

(ঘ) রান করার কমান্ড:
go run 15_DATABASE_ENGINEERING/05_Database_Connection.go
===============================================================================
*/

// --- মিনিমাল ইন-মেমরি database/sql/driver স্টাব ---

type userRecord struct {
	id    int64
	name  string
	email string
}

type memStore struct {
	mu    sync.RWMutex
	users []userRecord
}

var globalStore = &memStore{
	users: []userRecord{
		{id: 1, name: "Tariqul Islam", email: "tariq@google.com"},
		{id: 2, name: "Nusrat Jahan", email: "nusrat@meta.com"},
	},
}

type memDriver struct{}

func (d *memDriver) Open(dsn string) (driver.Conn, error) {
	if strings.Contains(dsn, "invalid") {
		return nil, errors.New("connection refused: invalid DSN")
	}
	return &memConn{store: globalStore}, nil
}

type memConn struct {
	store  *memStore
	closed bool
}

func (c *memConn) Prepare(query string) (driver.Stmt, error) { return nil, errors.New("not implemented") }
func (c *memConn) Close() error                              { c.closed = true; return nil }
func (c *memConn) Begin() (driver.Tx, error)                 { return nil, errors.New("use BeginTx") }

// Ping মেথড db.PingContext() সাপোর্ট করার জন্য driver.Pinger ইমপ্লিমেন্ট করে
func (c *memConn) Ping(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if c.closed {
		return driver.ErrBadConn
	}
	return nil
}

func (c *memConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.store.mu.RLock()
	defer c.store.mu.RUnlock()

	var matched []userRecord
	if len(args) > 0 {
		targetID, ok := args[0].Value.(int64)
		if ok {
			for _, u := range c.store.users {
				if u.id == targetID {
					matched = append(matched, u)
				}
			}
		}
	} else {
		matched = append(matched, c.store.users...)
	}
	return &memRows{data: matched}, nil
}

func (c *memConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(query)), "INSERT") && len(args) == 2 {
		c.store.mu.Lock()
		defer c.store.mu.Unlock()
		newID := int64(len(c.store.users) + 1)
		c.store.users = append(c.store.users, userRecord{
			id:    newID,
			name:  fmt.Sprint(args[0].Value),
			email: fmt.Sprint(args[1].Value),
		})
		return driver.RowsAffected(1), nil
	}
	return driver.RowsAffected(0), nil
}

type memRows struct {
	data []userRecord
	idx  int
}

func (r *memRows) Columns() []string { return []string{"id", "name", "email"} }
func (r *memRows) Close() error      { return nil }
func (r *memRows) Next(dest []driver.Value) error {
	if r.idx >= len(r.data) {
		return io.EOF
	}
	u := r.data[r.idx]
	dest[0] = u.id
	dest[1] = u.name
	dest[2] = u.email
	r.idx++
	return nil
}

func init() {
	sql.Register("memdb", &memDriver{})
}

// --- মূল অ্যাপ্লিকেশন কোড ---

type User struct {
	ID    int64
	Name  string
	Email string
}

func connectDatabase(ctx context.Context, dsn string) (*sql.DB, error) {
	// ধাপ ১: sql.Open শুধু DB হ্যান্ডেল ও কনফিগারেশন তৈরি করে (Lazy connection)
	db, err := sql.Open("memdb", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql.Open failed: %w", err)
	}

	// ধাপ ২: টাইমআউটসহ PingContext করে আসল কানেকশন যাচাই করা
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database ping failed: %w", err)
	}
	return db, nil
}

func fetchUserByID(ctx context.Context, db *sql.DB, id int64) (User, error) {
	var u User
	// QueryRowContext-এ সবসময় parameterized placeholder ব্যবহার করুন (SQL Injection প্রতিরোধ)
	row := db.QueryRowContext(ctx, "SELECT id, name, email FROM users WHERE id = $1", id)
	if err := row.Scan(&u.ID, &u.Name, &u.Email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, fmt.Errorf("user %d not found: %w", id, err)
		}
		return User{}, err
	}
	return u, nil
}

func fetchAllUsers(ctx context.Context, db *sql.DB) ([]User, error) {
	rows, err := db.QueryContext(ctx, "SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	// মেমোরি ও কানেকশন লিক ঠেকাতে অবশ্যই rows.Close() করতে হবে
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	// ইটারেশনের সময় কোনো নেটওয়ার্ক/ডিকোডিং এরর হয়েছিল কি না তা যাচাই করা বাধ্যতামূলক
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

func main() {
	ctx := context.Background()

	dsn := "postgres://app_user:secret@localhost:5432/faang_db?sslmode=require"
	db, err := connectDatabase(ctx, dsn)
	if err != nil {
		log.Fatalf("কানেকশন ব্যর্থ: %v", err)
	}
	defer db.Close()

	fmt.Println("ডাটাবেজ কানেকশন সফলভাবে প্রতিষ্ঠিত হয়েছে!")

	// নতুন ইউজার যোগ করা
	if _, err := db.ExecContext(ctx, "INSERT INTO users (name, email) VALUES ($1, $2)", "Arif Hasan", "arif@amazon.com"); err != nil {
		log.Fatalf("ইনসার্ট এরর: %v", err)
	}

	// নির্দিষ্ট ইউজার পড়া
	u, err := fetchUserByID(ctx, db, 1)
	if err != nil {
		log.Fatalf("ইউজার খুঁজতে এরর: %v", err)
	}
	fmt.Printf("একক ইউজার: %+v\n", u)

	// সব ইউজার পড়া
	users, err := fetchAllUsers(ctx, db)
	if err != nil {
		log.Fatalf("সব ইউজার পড়তে এরর: %v", err)
	}
	fmt.Printf("মোট ইউজার (%d): %+v\n", len(users), users)
}
