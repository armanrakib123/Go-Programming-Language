package gormpattern

import (
	"testing"
	"time"
)

func TestFilterActive(t *testing.T) {
	now := time.Now()
	items := []SoftDeleteModel{{ID: 1, Name: "A"}, {ID: 2, Name: "B", DeletedAt: &now}}
	got := FilterActive(items)
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("expected 1 active item, got %+v", got)
	}
}
