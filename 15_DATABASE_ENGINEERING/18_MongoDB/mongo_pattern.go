package mongodbpattern

// ProductDoc MongoDB BSON ডকুমেন্ট মডেলিং উদাহরণ (JSON/BSON ট্যাগসহ)।
type ProductDoc struct {
	ID         string         `json:"id" bson:"_id,omitempty"`
	Title      string         `json:"title" bson:"title"`
	Attributes map[string]any `json:"attributes" bson:"attributes"`
}

func MatchCategory(docs []ProductDoc, category string) []ProductDoc {
	var out []ProductDoc
	for _, d := range docs {
		if d.Attributes["category"] == category {
			out = append(out, d)
		}
	}
	return out
}
