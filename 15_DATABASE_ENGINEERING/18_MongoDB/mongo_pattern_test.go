package mongodbpattern

import "testing"

func TestMatchCategory(t *testing.T) {
	docs := []ProductDoc{
		{ID: "1", Title: "Book", Attributes: map[string]any{"category": "edu"}},
		{ID: "2", Title: "Phone", Attributes: map[string]any{"category": "tech"}},
	}
	got := MatchCategory(docs, "tech")
	if len(got) != 1 || got[0].ID != "2" {
		t.Fatalf("unexpected result: %+v", got)
	}
}
