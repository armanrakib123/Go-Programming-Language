//go:build ignore

package main

// ============================================================================
// বিষয়: Chain of Responsibility (অনুরোধ ধাপে ধাপে ফিল্টার/ভ্যালিডেট করা)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/11_Chain_Of_Responsibility.go
// ============================================================================

import (
	"errors"
	"fmt"
)

type Request struct {
	Authenticated bool
	Amount        int
}

type Handler interface {
	SetNext(Handler) Handler
	Handle(Request) error
}

type BaseHandler struct{ next Handler }

func (b *BaseHandler) SetNext(h Handler) Handler { b.next = h; return h }
func (b *BaseHandler) Next(r Request) error {
	if b.next != nil {
		return b.next.Handle(r)
	}
	return nil
}

type AuthCheck struct{ BaseHandler }

func (a *AuthCheck) Handle(r Request) error {
	if !r.Authenticated {
		return errors.New("unauthenticated")
	}
	return a.Next(r)
}

type AmountCheck struct{ BaseHandler }

func (a *AmountCheck) Handle(r Request) error {
	if r.Amount <= 0 {
		return errors.New("invalid amount")
	}
	return a.Next(r)
}

func main() {
	h1 := &AuthCheck{}
	h1.SetNext(&AmountCheck{})
	fmt.Println("Valid req:", h1.Handle(Request{Authenticated: true, Amount: 100}))
	fmt.Println("Invalid req:", h1.Handle(Request{Authenticated: true, Amount: -5}))
}
