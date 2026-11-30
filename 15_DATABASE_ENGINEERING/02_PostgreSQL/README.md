# PostgreSQL ইঞ্জিনিয়ারিং ও Go (`pgx/v5`)

**PostgreSQL** হলো বিশ্বের সবচেয়ে অ্যাডভান্সড ওপেন-সোর্স `ORDBMS`। FAANG এবং আধুনিক Go মাইক্রোসার্ভিসে PostgreSQL ডি-ফ্যাক্টো স্ট্যান্ডার্ড—কারণ এর রয়েছে শক্তিশালী **MVCC**, `JSONB`, `GIN/GiST` ইনডেক্স, `Partial Index`, `Advisory Locks`, এবং `SERIALIZABLE (SSI)` আইসোলেশন।

---

## ১. PostgreSQL আর্কিটেকচার ও MVCC

- **Process-based Architecture:** প্রতিটি ক্লায়েন্ট কানেকশনের জন্য একটি OS প্রসেস তৈরি হয়। তাই হাজারো কানেকশনের জন্য **PgBouncer** (Transaction Pooling মোড) অথবা অ্যাপ্লিকেশনে ভালো কানেকশন পুলিং অপরিহার্য।
- **MVCC (`Tuple Versioning`):** PostgreSQL রো আপডেট করলে পুরোনো রো সাথে সাথে মুছে না—নতুন ভার্সন লেখে এবং পুরোনোটি `VACUUM` প্রসেসের মাধ্যমে পরে পরিষ্কার করে (Dead Tuples)।
- **WAL (`Write-Ahead Log`):** সব পরিবর্তন আগে ডিস্কের WAL-এ যায়, যা ক্র্যাশ রিকভারি এবং Streaming Replication সম্ভব করে।

---

## ২. প্রোডাকশন স্কিমা ডিজাইন (`PostgreSQL`)

```sql
CREATE TABLE orders (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT NOT NULL,
    status      TEXT NOT NULL CHECK (status IN ('pending', 'paid', 'cancelled')),
    total_cents BIGINT NOT NULL CHECK (total_cents >= 0),
    metadata    JSONB NOT NULL DEFAULT '{}'::jsonb,
    version     INT NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Foreign Key / Filter কলামে ইনডেক্স (Postgres নিজে তৈরি করে না!)
CREATE INDEX idx_orders_user_created ON orders (user_id, created_at DESC);

-- Partial Index: শুধু পেন্ডিং অর্ডারের ওপর ছোট ও ফাস্ট ইনডেক্স
CREATE INDEX idx_orders_pending ON orders (created_at) WHERE status = 'pending';

-- JSONB কলামে GIN Index
CREATE INDEX idx_orders_metadata_gin ON orders USING GIN (metadata);
```

---

## ৩. প্রোডাকশনে `pgx/v5` + `pgxpool` ব্যবহার (বাইনারি প্রোটোকল)

`database/sql`-এর ওপর `lib/pq` এখন মেইনটেন্যান্স মোডে আছে; প্রোডাকশনে **`github.com/jackc/pgx/v5/pgxpool`** ব্যবহার করা হয় কারণ এটি PostgreSQL-এর নেটিভ বাইনারি প্রোটোকল, `COPY`, `Listen/Notify`, এবং `Batch` সাপোর্ট করে:

```go
package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}
	cfg.MaxConns = 25
	cfg.MinConns = 5
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.HealthCheckPeriod = 30 * time.Second

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}
```

---

## ৪. `Advisory Locks` ও `SKIP LOCKED`

- **Job Queue Worker:** `SELECT id, payload FROM jobs WHERE status = 'queued' ORDER BY id LIMIT 10 FOR UPDATE SKIP LOCKED;`
- **UPSERT (`ON CONFLICT`):**
  ```sql
  INSERT INTO user_settings (user_id, theme)
  VALUES ($1, $2)
  ON CONFLICT (user_id) DO UPDATE SET theme = EXCLUDED.theme, updated_at = NOW();
  ```

---

## ৫. অফলাইন Pure-Go প্যাকেজ রান

এই ফোল্ডারে `postgres_store.go` তে PostgreSQL-স্টাইল Repository প্যাটার্ন (Optimistic Locking `version` চেক + `UPSERT` + `Keyset Pagination`) Pure Go-তে ইমপ্লিমেন্ট ও টেস্ট করা হয়েছে:
```bash
go test -v ./15_DATABASE_ENGINEERING/02_PostgreSQL/...
```
