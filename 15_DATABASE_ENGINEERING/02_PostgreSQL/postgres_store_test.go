package postgresql

import (
	"context"
	"errors"
	"testing"
)

func TestPostgresStore_OptimisticLockingAndKeyset(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryPostgresStore()

	var createdIDs []int64
	for i := 0; i < 5; i++ {
		o, err := store.Upsert(ctx, Order{
			UserID:     101,
			Status:     "pending",
			TotalCents: int64((i + 1) * 1000),
		})
		if err != nil {
			t.Fatalf("unexpected upsert error: %v", err)
		}
		createdIDs = append(createdIDs, o.ID)
	}

	// Optimistic update: version 1 -> 2 সফল হওয়া উচিত
	updated, err := store.UpdateStatusOptimistic(ctx, createdIDs[0], 1, "paid")
	if err != nil {
		t.Fatalf("expected optimistic update to succeed, got %v", err)
	}
	if updated.Version != 2 || updated.Status != "paid" {
		t.Fatalf("unexpected updated order: %+v", updated)
	}

	// পুরোনো version (1) দিয়ে আবার আপডেট করলে ErrVersionConflict আশা করা হচ্ছে
	_, err = store.UpdateStatusOptimistic(ctx, createdIDs[0], 1, "cancelled")
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("expected ErrVersionConflict, got %v", err)
	}

	// Keyset pagination: প্রথমে ২টি, তারপর cursor দিয়ে পরের ২টি
	page1, err := store.ListByUserKeyset(ctx, 101, 0, 2)
	if err != nil || len(page1) != 2 {
		t.Fatalf("expected 2 items on page1, got %d, err=%v", len(page1), err)
	}
	if page1[0].ID != 5 || page1[1].ID != 4 {
		t.Fatalf("unexpected page1 order: %+v", page1)
	}

	page2, err := store.ListByUserKeyset(ctx, 101, page1[1].ID, 2)
	if err != nil || len(page2) != 2 {
		t.Fatalf("expected 2 items on page2, got %d, err=%v", len(page2), err)
	}
	if page2[0].ID != 3 || page2[1].ID != 2 {
		t.Fatalf("unexpected page2 order: %+v", page2)
	}
}
