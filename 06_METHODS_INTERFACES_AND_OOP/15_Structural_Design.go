//go:build ignore

package main

// ============================================================================
// বিষয়: Structural Design (Accept Interfaces, Return Structs নীতি)
// ============================================================================
// (ক) কী এবং কেন:
// Go ইঞ্জিনিয়ারিং-এর অন্যতম সোনালী নীতি: "Accept interfaces, return structs."
//   - ফাংশন বা কন্সট্রাক্টর dependency হিসেবে `interface` নেবে → টেস্টে সহজে mock করা যায়।
//   - ফাংশন return করবে concrete `struct` → কলার পুরো ফিল্ড/মেথড পায় এবং ভবিষ্যতে নতুন
//     মেথড যোগ করলেও existing code ভাঙে না।
//
// (গ) রান করার কমান্ড:
// go run 06_METHODS_INTERFACES_AND_OOP/15_Structural_Design.go
// ============================================================================

import (
	"errors"
	"fmt"
)

type UserStore interface {
	FindName(id string) (string, error)
}

type InMemoryUserStore struct {
	data map[string]string
}

func NewInMemoryUserStore() *InMemoryUserStore {
	return &InMemoryUserStore{
		data: map[string]string{"u1": "তানভীর", "u2": "মিম"},
	}
}

func (s *InMemoryUserStore) FindName(id string) (string, error) {
	name, ok := s.data[id]
	if !ok {
		return "", errors.New("ইউজার পাওয়া যায়নি")
	}
	return name, nil
}

// UserProfileService interface গ্রহণ করে (decoupled & testable)
type UserProfileService struct {
	store UserStore
}

// Return করছে concrete *UserProfileService
func NewUserProfileService(store UserStore) *UserProfileService {
	return &UserProfileService{store: store}
}

func (p *UserProfileService) Greeting(id string) string {
	name, err := p.store.FindName(id)
	if err != nil {
		return "স্বাগতম, অতিথি!"
	}
	return fmt.Sprintf("স্বাগতম, %s!", name)
}

func main() {
	store := NewInMemoryUserStore()
	svc := NewUserProfileService(store)
	fmt.Println(svc.Greeting("u1"))
	fmt.Println(svc.Greeting("u99"))
}
