package gormpattern

import "time"

// SoftDeleteModel GORM-এর `gorm.Model` ও `DeletedAt` soft-delete প্যাটার্ন দেখায়।
type SoftDeleteModel struct {
	ID        uint
	Name      string
	DeletedAt *time.Time
}

func FilterActive(items []SoftDeleteModel) []SoftDeleteModel {
	var active []SoftDeleteModel
	for _, it := range items {
		if it.DeletedAt == nil {
			active = append(active, it)
		}
	}
	return active
}
