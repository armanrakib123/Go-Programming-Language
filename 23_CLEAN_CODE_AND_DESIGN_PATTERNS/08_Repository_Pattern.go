//go:build ignore

package main

// ============================================================================
// বিষয়: Repository Pattern (ডোমেইন লজিক থেকে ডেটাবেস বিবরণ আলাদা রাখা)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/08_Repository_Pattern.go
// ============================================================================

import (
	"errors"
	"fmt"
)

type Product struct {
	ID    string
	Title string
}

type ProductRepository interface {
	Save(Product) error
	FindByID(id string) (Product, error)
}

type MemProductRepo struct{ items map[string]Product }

func (r *MemProductRepo) Save(p Product) error { r.items[p.ID] = p; return nil }
func (r *MemProductRepo) FindByID(id string) (Product, error) {
	p, ok := r.items[id]
	if !ok {
		return Product{}, errors.New("not found")
	}
	return p, nil
}

func main() {
	var repo ProductRepository = &MemProductRepo{items: make(map[string]Product)}
	_ = repo.Save(Product{ID: "p1", Title: "Mechanical Keyboard"})
	fmt.Println(repo.FindByID("p1"))
}
