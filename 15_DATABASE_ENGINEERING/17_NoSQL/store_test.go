package nosql

import "testing"

func TestCollectionUpsertAndFind(t *testing.T) {
	col := NewCollection()
	col.Upsert("prod-1", Document{"name": "Pixel", "price": 799})
	doc, ok := col.FindByID("prod-1")
	if !ok || doc["name"] != "Pixel" {
		t.Fatalf("unexpected doc: %+v", doc)
	}
}
