//go:build ignore

package main

// ============================================================================
// বিষয়: Circuit Breaker Pattern (Closed -> Open -> Half-Open State Machine)
// ============================================================================
// (ক) কী এবং কেন:
// ডাউনস্ট্রিম সার্ভিস ভেঙে পড়লে বারবার কল করে পুরো সিস্টেমকে Cascading Failure-এ
// ফেলা থেকে বাঁচাতে Circuit Breaker ব্যবহৃত হয়:
//   - Closed: স্বাভাবিক কল চলে; পরপর N বার ব্যর্থ হলে Open হয়।
//   - Open:   তাৎক্ষণিক fail-fast করে (ডাউনস্ট্রিমে চাপ দেয় না); cooldown শেষে Half-Open হয়।
//   - Half-Open: সীমিত ট্রায়াল রিকোয়েস্ট পাঠায়; সফল হলে Closed, ব্যর্থ হলে আবার Open!
//
// (গ) রান করার কমান্ড:
// go run 17_MICROSERVICES_ARCHITECTURE/14_Circuit_Breaker.go
// ============================================================================

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

var ErrCircuitOpen = errors.New("circuit breaker is open")

type CircuitBreaker struct {
	mu          sync.Mutex
	state       State
	failures    int
	maxFailures int
	cooldown    time.Duration
	openedAt    time.Time
}

func NewCircuitBreaker(maxFailures int, cooldown time.Duration) *CircuitBreaker {
	return &CircuitBreaker{state: StateClosed, maxFailures: maxFailures, cooldown: cooldown}
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
	cb.mu.Lock()
	if cb.state == StateOpen {
		if time.Since(cb.openedAt) < cb.cooldown {
			cb.mu.Unlock()
			return ErrCircuitOpen
		}
		cb.state = StateHalfOpen
	}
	cb.mu.Unlock()

	err := fn()

	cb.mu.Lock()
	defer cb.mu.Unlock()
	if err != nil {
		cb.failures++
		if cb.failures >= cb.maxFailures || cb.state == StateHalfOpen {
			cb.state = StateOpen
			cb.openedAt = time.Now()
		}
		return err
	}
	cb.failures = 0
	cb.state = StateClosed
	return nil
}

func main() {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)
	failFn := func() error { return errors.New("db down") }
	okFn := func() error { return nil }

	fmt.Println("1:", cb.Execute(failFn))
	fmt.Println("2:", cb.Execute(failFn))
	fmt.Println("3 (Open fail-fast):", cb.Execute(okFn))

	time.Sleep(60 * time.Millisecond)
	fmt.Println("4 (Half-Open -> Closed):", cb.Execute(okFn))
}
