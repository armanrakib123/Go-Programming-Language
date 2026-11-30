package mysqlstore

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

/*
===============================================================================
বিষয়: MySQL DSN Builder, Batch Insert & ON DUPLICATE KEY UPDATE প্যাটার্ন
===============================================================================
(ক) কী এবং কেন:
MySQL-এ প্রোডাকশন পারফরম্যান্সের জন্য:
1. সঠিক DSN প্যারামিটার (`parseTime=true`, `utf8mb4`, `timeout`) সেট করা।
2. একটার পর একটা INSERT না করে Batch Multi-Row INSERT ব্যবহার করা (network round-trip কমায়)।
3. `INSERT ... ON DUPLICATE KEY UPDATE` দিয়ে কাউন্টার/মেট্রিক অ্যাটমিকভাবে আপডেট করা।

(খ) রান/টেস্ট কমান্ড:
go test -v ./15_DATABASE_ENGINEERING/03_MySQL/...
===============================================================================
*/

// DSNConfig MySQL কানেকশন স্ট্রিং কনফিগারেশন।
type DSNConfig struct {
	User      string
	Password  string
	Host      string
	Port      int
	Database  string
	ParseTime bool
	Charset   string
}

// BuildDSN নিরাপদ ও প্রোডাকশন-রেডি MySQL DSN তৈরি করে।
func BuildDSN(cfg DSNConfig) string {
	if cfg.Port == 0 {
		cfg.Port = 3306
	}
	if cfg.Charset == "" {
		cfg.Charset = "utf8mb4"
	}
	params := url.Values{}
	params.Set("charset", cfg.Charset)
	params.Set("loc", "UTC")
	if cfg.ParseTime {
		params.Set("parseTime", "true")
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?%s",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Database, params.Encode())
}

// Product হলো MySQL ইনভেন্টরি টেবিলের মডেল।
type Product struct {
	SKU   string
	Name  string
	Stock int
}

// BuildBatchInsertSQL Nটি প্রোডাক্টের জন্য parameterized `?` প্লেসহোল্ডারসহ SQL ও আর্গুমেন্ট তৈরি করে।
func BuildBatchInsertSQL(products []Product) (string, []any) {
	if len(products) == 0 {
		return "", nil
	}
	placeholders := make([]string, 0, len(products))
	args := make([]any, 0, len(products)*3)
	for _, p := range products {
		placeholders = append(placeholders, "(?, ?, ?)")
		args = append(args, p.SKU, p.Name, p.Stock)
	}
	query := "INSERT INTO products (sku, name, stock) VALUES " +
		strings.Join(placeholders, ", ") +
		" ON DUPLICATE KEY UPDATE name = VALUES(name), stock = stock + VALUES(stock)"
	return query, args
}

// InMemoryMySQLStore MySQL-এর ON DUPLICATE KEY UPDATE আচরণ সিমুলেট করে।
type InMemoryMySQLStore struct {
	mu       sync.RWMutex
	products map[string]Product
}

func NewInMemoryMySQLStore() *InMemoryMySQLStore {
	return &InMemoryMySQLStore{products: make(map[string]Product)}
}

func (s *InMemoryMySQLStore) BatchUpsert(ctx context.Context, items []Product) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, item := range items {
		if existing, ok := s.products[item.SKU]; ok {
			existing.Name = item.Name
			existing.Stock += item.Stock
			s.products[item.SKU] = existing
		} else {
			s.products[item.SKU] = item
		}
	}
	return nil
}

func (s *InMemoryMySQLStore) GetBySKU(sku string) (Product, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.products[sku]
	return p, ok
}
