package postgresql

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"
)

/*
===============================================================================
বিষয়: PostgreSQL Repository Pattern (Optimistic Locking, Upsert & Keyset Pagination)
===============================================================================
(ক) কী এবং কেন:
প্রোডাকশন PostgreSQL সার্ভিসে সাধারণত:
1. Optimistic Locking (`version` কলাম) দিয়ে Lost Update ঠেকানো হয়।
2. `INSERT ... ON CONFLICT DO UPDATE` (Upsert) দিয়ে idempotent write করা হয়।
3. `OFFSET`-এর বদলে `Keyset (Cursor) Pagination` ব্যবহার করে O(log N) রিড পাওয়া যায়।

(খ) রান/টেস্ট কমান্ড:
go test -v ./15_DATABASE_ENGINEERING/02_PostgreSQL/...
===============================================================================
*/

var (
	ErrNotFound        = errors.New("record not found")
	ErrVersionConflict = errors.New("optimistic locking conflict: stale version")
)

// Order হলো PostgreSQL orders টেবিলের ডোমেইন মডেল।
type Order struct {
	ID         int64
	UserID     int64
	Status     string
	TotalCents int64
	Version    int
	CreatedAt  time.Time
}

// OrderRepository PostgreSQL-স্টাইল ডেটা অ্যাক্সেস কনট্র্যাক্ট।
type OrderRepository interface {
	Upsert(ctx context.Context, order Order) (Order, error)
	UpdateStatusOptimistic(ctx context.Context, id int64, expectedVersion int, newStatus string) (Order, error)
	ListByUserKeyset(ctx context.Context, userID int64, cursorID int64, limit int) ([]Order, error)
}

// InMemoryPostgresStore Pure-Go থ্রেড-সেফ স্টোর যা PostgreSQL আচরণ সিমুলেট করে।
type InMemoryPostgresStore struct {
	mu     sync.RWMutex
	nextID int64
	orders map[int64]Order
}

func NewInMemoryPostgresStore() *InMemoryPostgresStore {
	return &InMemoryPostgresStore{
		nextID: 1,
		orders: make(map[int64]Order),
	}
}

// Upsert: ID == 0 হলে INSERT, না থাকলে ON CONFLICT (id) DO UPDATE সিমুলেট করে।
func (s *InMemoryPostgresStore) Upsert(ctx context.Context, order Order) (Order, error) {
	if err := ctx.Err(); err != nil {
		return Order{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if order.ID == 0 {
		order.ID = s.nextID
		s.nextID++
		order.Version = 1
		if order.CreatedAt.IsZero() {
			order.CreatedAt = time.Now().UTC()
		}
		s.orders[order.ID] = order
		return order, nil
	}

	existing, ok := s.orders[order.ID]
	if !ok {
		order.Version = 1
		if order.CreatedAt.IsZero() {
			order.CreatedAt = time.Now().UTC()
		}
		s.orders[order.ID] = order
		return order, nil
	}

	existing.Status = order.Status
	existing.TotalCents = order.TotalCents
	existing.Version++
	s.orders[order.ID] = existing
	return existing, nil
}

// UpdateStatusOptimistic: WHERE id = $1 AND version = $2 SET status = $3, version = version + 1
func (s *InMemoryPostgresStore) UpdateStatusOptimistic(ctx context.Context, id int64, expectedVersion int, newStatus string) (Order, error) {
	if err := ctx.Err(); err != nil {
		return Order{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.orders[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	if existing.Version != expectedVersion {
		return Order{}, ErrVersionConflict
	}

	existing.Status = newStatus
	existing.Version++
	s.orders[id] = existing
	return existing, nil
}

// ListByUserKeyset: WHERE user_id = $1 AND ($2 = 0 OR id < $2) ORDER BY id DESC LIMIT $3
func (s *InMemoryPostgresStore) ListByUserKeyset(ctx context.Context, userID int64, cursorID int64, limit int) ([]Order, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	var matched []Order
	for _, o := range s.orders {
		if o.UserID != userID {
			continue
		}
		if cursorID > 0 && o.ID >= cursorID {
			continue
		}
		matched = append(matched, o)
	}

	sort.Slice(matched, func(i, j int) bool {
		return matched[i].ID > matched[j].ID
	})

	if len(matched) > limit {
		matched = matched[:limit]
	}
	return matched, nil
}
