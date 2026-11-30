package sqlitestore

import (
	"context"
	"errors"
	"maps"
	"sync"
)

/*
===============================================================================
বিষয়: SQLite WAL Concurrency Model (Single-Writer + Concurrent Snapshot Readers)
===============================================================================
(ক) কী এবং কেন:
SQLite WAL মোডে রিডার রাইটারকে ব্লক করে না এবং রাইটার রিডারকে ব্লক করে না—কিন্তু
একসাথে দুজন রাইটার লিখতে পারে না। Go-তে এটি হ্যান্ডেল করার সেরা উপায় হলো:
- রাইটের জন্য সিঙ্গেল রাইটার লক / `SetMaxOpenConns(1)`
- রিডের জন্য RWMutex বা রিড-অনলি পুল

(খ) রান/টেস্ট কমান্ড:
go test -v ./15_DATABASE_ENGINEERING/04_SQLite/...
===============================================================================
*/

var ErrKeyNotFound = errors.New("key not found")

// RecommendedPragmas প্রোডাকশন SQLite-এর জন্য অবশ্যপাঠ্য PRAGMA তালিকা।
func RecommendedPragmas() []string {
	return []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA temp_store = MEMORY;",
	}
}

// WALKVStore SQLite WAL-এর সিঙ্গেল-রাইটার / মাল্টি-রিডার আচরণ মডেল করে।
type WALKVStore struct {
	writeMu sync.Mutex   // শুধুমাত্র ১ জন রাইটার একবারে লিখতে পারবে
	snapMu  sync.RWMutex // স্ন্যাপশট রেফারেন্স সোয়াপ করার জন্য মাইক্রো-লক
	data    map[string]string
}

func NewWALKVStore() *WALKVStore {
	return &WALKVStore{
		data: make(map[string]string),
	}
}

// Set সিঙ্গেল-রাইটার লক নিয়ে নতুন স্ন্যাপশট তৈরি করে যাতে চলমান রিডাররা ব্লক না হয়।
func (s *WALKVStore) Set(ctx context.Context, key, value string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	s.snapMu.RLock()
	next := maps.Clone(s.data)
	s.snapMu.RUnlock()

	next[key] = value

	s.snapMu.Lock()
	s.data = next
	s.snapMu.Unlock()
	return nil
}

// Get রিড-স্ন্যাপশট থেকে লক-ফ্রি (কনকারেন্ট) রিড করে।
func (s *WALKVStore) Get(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	s.snapMu.RLock()
	snap := s.data
	s.snapMu.RUnlock()

	val, ok := snap[key]
	if !ok {
		return "", ErrKeyNotFound
	}
	return val, nil
}
