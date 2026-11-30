//go:build ignore

package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

/*
===============================================================================
বিষয়: ডাটাবেজ কানেকশন পুলিং (`Database Connection Pooling`)
===============================================================================
(ক) কী এবং কেন:
প্রতিটি TCP + TLS + DB Authentication হ্যান্ডশেক করতে ২০–১০০ms সময় লাগে। হাই-ট্রাফিক সার্ভিসে
প্রতি রিকোয়েস্টে নতুন কানেকশন খুললে ডাটাবেজ ক্র্যাশ করবে। Go-এর `*sql.DB` বিল্ট-ইন কানেকশন পুল
ব্যবহার করে, যা কানেকশন পুনর্ব্যবহার করে।

(খ) ৪টি গুরুত্বপূর্ণ পুল সেটিংস:
1. `SetMaxOpenConns(N)`: পুল থেকে একসাথে সর্বোচ্চ কতগুলো কানেকশন খোলা যাবে।
   (ডাটাবেজের `max_connections` সীমার নিচে রাখতে হয়; নাহলে `too many connections` এরর আসে।)
2. `SetMaxIdleConns(M)`: অব্যবহৃত অবস্থায় কতগুলো কানেকশন পুলে রেডি থাকবে (`M <= N`)।
   (ডিফল্ট মাত্র ২! হাই-ট্রাফিকে এটি কম থাকলে কানেকশন বারবার খোলা-বন্ধ হয়—Connection Churn।)
3. `SetConnMaxLifetime(d)`: একটি কানেকশন সর্বোচ্চ কতক্ষণ বেঁচে থাকবে।
   (ডাটাবেজ/লোড ব্যালেন্সার সাইড থেকে কানেকশন কেটে দেওয়ার আগে রিফ্রেশ ও DNS রিব্যালেন্সিং-এর জন্য।)
4. `SetConnMaxIdleTime(d)`: অব্যবহৃত কানেকশন কতক্ষণ পর বন্ধ হবে।
   (ট্রাফিক স্পাইক কমে গেলে রিসোর্স রিলিজ করে।)

(গ) রান করার কমান্ড:
go run 15_DATABASE_ENGINEERING/06_Database_Pooling.go
===============================================================================
*/

type poolDriver struct {
	createdConns atomic.Int64
	closedConns  atomic.Int64
}

func (d *poolDriver) Open(_ string) (driver.Conn, error) {
	id := d.createdConns.Add(1)
	return &poolConn{id: id, drv: d}, nil
}

type poolConn struct {
	id  int64
	drv *poolDriver
}

func (c *poolConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *poolConn) Begin() (driver.Tx, error)           { return nil, errors.New("unsupported") }
func (c *poolConn) Close() error {
	c.drv.closedConns.Add(1)
	return nil
}
func (c *poolConn) Ping(ctx context.Context) error { return ctx.Err() }

func (c *poolConn) ExecContext(ctx context.Context, _ string, _ []driver.NamedValue) (driver.Result, error) {
	// ২০ms সিমুলেটেড ডাটাবেজ কুয়েরি লেটেন্সি
	select {
	case <-time.After(20 * time.Millisecond):
		return driver.RowsAffected(1), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

var drv = &poolDriver{}

func init() {
	sql.Register("pooldb", drv)
}

func configureProductionPool(db *sql.DB) {
	// প্রোডাকশন স্ট্যান্ডার্ড সেটিংস (উদাহরণস্বরূপ ৫টি মাইক্রোসার্ভিস পড থাকলে প্রতি পডে 20 * 5 = 100 DB conns)
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(5) // MaxOpenConns-এর সমান বা কাছাকাছি রাখলে Connection Churn কমে
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
}

func main() {
	db, err := sql.Open("pooldb", "memory://pool-test")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	configureProductionPool(db)

	ctx := context.Background()
	const workers = 20

	var wg sync.WaitGroup
	start := time.Now()

	// ২০টি কনকারেন্ট গোরুটিন একসাথে কুয়েরি চালাবে, কিন্তু MaxOpenConns = 5 থাকায়
	// সর্বোচ্চ ৫টি আসল DB কানেকশনই তৈরি হবে এবং বাকি গোরুটিনগুলো অপেক্ষা করে কানেকশন পুনর্ব্যবহার করবে।
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			qCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			if _, err := db.ExecContext(qCtx, "UPDATE metrics SET hits = hits + 1"); err != nil {
				fmt.Printf("Worker %d failed: %v\n", workerID, err)
			}
		}(i)
	}
	wg.Wait()

	stats := db.Stats()
	fmt.Printf("২০টি কনকারেন্ট কুয়েরি সম্পন্ন হয়েছে %v সময়ে\n", time.Since(start).Round(time.Millisecond))
	fmt.Printf("মোট তৈরি হওয়া DB কানেকশন: %d (MaxOpenConns=5 ছিল)\n", drv.createdConns.Load())
	fmt.Printf("DBStats -> OpenConnections: %d, InUse: %d, Idle: %d, WaitCount: %d, WaitDuration: %v\n",
		stats.OpenConnections, stats.InUse, stats.Idle, stats.WaitCount, stats.WaitDuration)
}
