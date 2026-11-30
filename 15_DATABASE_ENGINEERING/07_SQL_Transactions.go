//go:build ignore

package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"maps"
	"strings"
	"sync"
)

/*
===============================================================================
বিষয়: SQL ট্রানজ্যাকশন (`Transactions, Commit, Rollback & Isolation`)
===============================================================================
(ক) কী এবং কেন:
একাধিক SQL অপারেশনকে একটি অ্যাটমিক ইউনিটে (All-or-Nothing) চালানোর জন্য ট্রানজ্যাকশন ব্যবহার হয়।
যেমন: একাউন্ট A থেকে টাকা কাটা এবং একাউন্ট B-তে যোগ করা।

(খ) কীভাবে কাজ করে:
1. `db.BeginTx(ctx, &sql.TxOptions{Isolation: ...})` দিয়ে ট্রানজ্যাকশন শুরু।
2. `defer tx.Rollback()` লেখা জরুরি—যাতে এরর বা প্যানিক হলে অটোমেটিক রোলব্যাক হয়।
   (`tx.Commit()` সফল হলে `defer tx.Rollback()` নিরীহভাবে `sql.ErrTxDone` ফেরত দেয়।)
3. সব অপারেশন সফল হলে `tx.Commit()`।

(গ) FAANG টিপ:
একটি হেল্পার `withTx(ctx, db, fn)` ব্যবহার করলে বয়লারপ্লেট কমে এবং প্যানিক রিকভারিসহ
নিরাপদ রোলব্যাক নিশ্চিত হয়।

(ঘ) রান করার কমান্ড:
go run 15_DATABASE_ENGINEERING/07_SQL_Transactions.go
===============================================================================
*/

// --- ট্রানজ্যাকশন সাপোর্টসহ ইন-মেমরি database/sql/driver ---

type ledgerDB struct {
	mu       sync.Mutex
	balances map[int64]int64
}

var ledger = &ledgerDB{
	balances: map[int64]int64{
		1: 1000,
		2: 500,
	},
}

type txDriver struct{}

func (d *txDriver) Open(string) (driver.Conn, error) { return &txConn{db: ledger}, nil }

type txConn struct {
	db     *ledgerDB
	active *memTx
}

func (c *txConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("unsupported") }
func (c *txConn) Close() error                        { return nil }
func (c *txConn) Begin() (driver.Tx, error)           { return c.BeginTx(context.Background(), driver.TxOptions{}) }

func (c *txConn) BeginTx(_ context.Context, _ driver.TxOptions) (driver.Tx, error) {
	c.db.mu.Lock()
	// ট্রানজ্যাকশনের শুরুতে একটি স্ন্যাপশট কপি নিচ্ছি যাতে Rollback করলে আগের অবস্থায় ফেরা যায়
	snapshot := maps.Clone(c.db.balances)
	tx := &memTx{conn: c, workingCopy: snapshot}
	c.active = tx
	return tx, nil
}

func (c *txConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	id := args[0].Value.(int64)
	var bal int64
	if c.active != nil {
		bal = c.active.workingCopy[id]
	} else {
		c.db.mu.Lock()
		bal = c.db.balances[id]
		c.db.mu.Unlock()
	}
	return &balRows{balance: bal}, nil
}

func (c *txConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	targetMap := c.db.balances
	if c.active != nil {
		targetMap = c.active.workingCopy
	}
	q := strings.ToUpper(query)
	if strings.Contains(q, "DEBIT") {
		amount := args[0].Value.(int64)
		id := args[1].Value.(int64)
		if targetMap[id] < amount {
			return driver.RowsAffected(0), nil
		}
		targetMap[id] -= amount
		return driver.RowsAffected(1), nil
	}
	if strings.Contains(q, "CREDIT") {
		amount := args[0].Value.(int64)
		id := args[1].Value.(int64)
		if _, ok := targetMap[id]; !ok {
			return nil, fmt.Errorf("account %d does not exist", id)
		}
		targetMap[id] += amount
		return driver.RowsAffected(1), nil
	}
	return driver.RowsAffected(0), nil
}

type memTx struct {
	conn        *txConn
	workingCopy map[int64]int64
	done        bool
}

func (t *memTx) Commit() error {
	if t.done {
		return sql.ErrTxDone
	}
	t.done = true
	t.conn.db.balances = t.workingCopy
	t.conn.active = nil
	t.conn.db.mu.Unlock()
	return nil
}

func (t *memTx) Rollback() error {
	if t.done {
		return sql.ErrTxDone
	}
	t.done = true
	t.conn.active = nil
	t.conn.db.mu.Unlock()
	return nil
}

type balRows struct {
	balance int64
	read    bool
}

func (r *balRows) Columns() []string { return []string{"balance"} }
func (r *balRows) Close() error      { return nil }
func (r *balRows) Next(dest []driver.Value) error {
	if r.read {
		return io.EOF
	}
	dest[0] = r.balance
	r.read = true
	return nil
}

func init() {
	sql.Register("txmemdb", &txDriver{})
}

// --- প্রোডাকশন ট্রানজ্যাকশন হেল্পার ---

// withTx একটি জেনেরিক ট্রানজ্যাকশন র‍্যাপার: এরর বা প্যানিকে নিশ্চিতভাবে Rollback করে।
func withTx(ctx context.Context, db *sql.DB, opts *sql.TxOptions, fn func(*sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p) // রোলব্যাক করার পর মূল প্যানিক রি-থ্রো করা
		} else if err != nil {
			_ = tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()

	err = fn(tx)
	return err
}

func transfer(ctx context.Context, db *sql.DB, fromID, toID, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be positive")
	}
	opts := &sql.TxOptions{Isolation: sql.LevelSerializable}
	return withTx(ctx, db, opts, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, "DEBIT accounts SET balance = balance - $1 WHERE id = $2", amount, fromID)
		if err != nil {
			return err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("account %d has insufficient balance", fromID)
		}

		if _, err := tx.ExecContext(ctx, "CREDIT accounts SET balance = balance + $1 WHERE id = $2", amount, toID); err != nil {
			return err
		}
		return nil
	})
}

func getBalance(ctx context.Context, db *sql.DB, id int64) int64 {
	var bal int64
	_ = db.QueryRowContext(ctx, "SELECT balance FROM accounts WHERE id = $1", id).Scan(&bal)
	return bal
}

func main() {
	ctx := context.Background()
	db, err := sql.Open("txmemdb", "memory://ledger")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	fmt.Printf("প্রাথমিক ব্যালেন্স -> Acc1: %d, Acc2: %d\n", getBalance(ctx, db, 1), getBalance(ctx, db, 2))

	// ১. সফল ট্রান্সফার
	if err := transfer(ctx, db, 1, 2, 300); err != nil {
		fmt.Println("ট্রান্সফার ১ ব্যর্থ:", err)
	} else {
		fmt.Println("ট্রান্সফার ১ (300) সফল!")
	}
	fmt.Printf("বর্তমান ব্যালেন্স -> Acc1: %d, Acc2: %d\n", getBalance(ctx, db, 1), getBalance(ctx, db, 2))

	// ২. ব্যর্থ ট্রান্সফার (Acc 999 নেই -> Acc 1 থেকে টাকা কাটা হলেও Rollback হয়ে ফেরত আসবে!)
	if err := transfer(ctx, db, 1, 999, 200); err != nil {
		fmt.Println("ট্রান্সফার ২ ব্যর্থ (Rollback হয়েছে):", err)
	}
	fmt.Printf("রোলব্যাকের পর ব্যালেন্স -> Acc1: %d, Acc2: %d\n", getBalance(ctx, db, 1), getBalance(ctx, db, 2))
}
