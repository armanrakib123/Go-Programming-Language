//go:build ignore

package main

// ============================================================================
// বিষয়: Polymorphism (Go-তে ইন্টারফেসের মাধ্যমে রানটাইম পলিমরফিজম)
// ============================================================================
// (ক) কী এবং কেন:
// Java/C++-এর মতো inheritance না থাকলেও Go-তে interface-এর মাধ্যমে পরিষ্কার
// runtime polymorphism অর্জন করা যায়। একই `Notifier` স্লাইসে Email, SMS,
// এবং Slack নোটিফায়ার রেখে এক লুপে সবগুলোতে মেসেজ পাঠানো যায়।
//
// (গ) রান করার কমান্ড:
// go run 06_METHODS_INTERFACES_AND_OOP/12_Polymorphism.go
// ============================================================================

import "fmt"

type Notifier interface {
	Send(to, message string) error
}

type EmailNotifier struct{ From string }

func (e EmailNotifier) Send(to, msg string) error {
	fmt.Printf("[Email] From=%s To=%s: %s\n", e.From, to, msg)
	return nil
}

type SMSNotifier struct{ Provider string }

func (s SMSNotifier) Send(to, msg string) error {
	fmt.Printf("[SMS via %s] To=%s: %s\n", s.Provider, to, msg)
	return nil
}

type SlackNotifier struct{ Channel string }

func (sl SlackNotifier) Send(to, msg string) error {
	fmt.Printf("[Slack %s] @%s: %s\n", sl.Channel, to, msg)
	return nil
}

func broadcastAlert(notifiers []Notifier, user, alert string) {
	for _, n := range notifiers {
		_ = n.Send(user, alert)
	}
}

func main() {
	channels := []Notifier{
		EmailNotifier{From: "alerts@google.local"},
		SMSNotifier{Provider: "Twilio"},
		SlackNotifier{Channel: "#prod-incidents"},
	}
	broadcastAlert(channels, "oncall-sre", "CPU ব্যবহার ৯০% ছাড়িয়েছে!")
}
