package mysqlstore

import (
	"context"
	"strings"
	"testing"
)

func TestBuildDSNAndBatchInsert(t *testing.T) {
	dsn := BuildDSN(DSNConfig{
		User:      "app",
		Password:  "secret",
		Host:      "db.internal",
		Port:      3306,
		Database:  "shop",
		ParseTime: true,
	})
	if !strings.Contains(dsn, "parseTime=true") || !strings.Contains(dsn, "charset=utf8mb4") {
		t.Fatalf("unexpected DSN: %s", dsn)
	}

	items := []Product{
		{SKU: "SKU-1", Name: "Keyboard", Stock: 10},
		{SKU: "SKU-2", Name: "Mouse", Stock: 5},
	}
	q, args := BuildBatchInsertSQL(items)
	if !strings.Contains(q, "(?, ?, ?), (?, ?, ?)") || len(args) != 6 {
		t.Fatalf("unexpected batch SQL: %s, args=%d", q, len(args))
	}

	store := NewInMemoryMySQLStore()
	if err := store.BatchUpsert(context.Background(), items); err != nil {
		t.Fatal(err)
	}
	// ডুপ্লিকেট SKU দিলে stock যোগ হবে (ON DUPLICATE KEY UPDATE)
	if err := store.BatchUpsert(context.Background(), []Product{{SKU: "SKU-1", Name: "Mechanical Keyboard", Stock: 15}}); err != nil {
		t.Fatal(err)
	}
	p, ok := store.GetBySKU("SKU-1")
	if !ok || p.Stock != 25 || p.Name != "Mechanical Keyboard" {
		t.Fatalf("unexpected product after duplicate upsert: %+v", p)
	}
}
