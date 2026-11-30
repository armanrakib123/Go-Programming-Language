//go:build ignore

package main

// ============================================================================
// বিষয়: Observer Pattern (Event Bus / Subscriber Notification)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/10_Observer_Pattern.go
// ============================================================================

import "fmt"

type Observer func(event string)

type Subject struct {
	observers []Observer
}

func (s *Subject) Subscribe(o Observer) { s.observers = append(s.observers, o) }
func (s *Subject) Notify(event string) {
	for _, o := range s.observers {
		o(event)
	}
}

func main() {
	bus := &Subject{}
	bus.Subscribe(func(e string) { fmt.Println("[Email] event:", e) })
	bus.Subscribe(func(e string) { fmt.Println("[Analytics] event:", e) })
	bus.Notify("ORDER_CONFIRMED")
}
