//go:build ignore

package main

// ============================================================================
// বিষয়: Adapter Pattern (অসামঞ্জস্যপূর্ণ লিগ্যাসি API-কে আধুনিক ইন্টারফেসে র‍্যাপ করা)
// ============================================================================
// (গ) রান করার কমান্ড:
// go run 23_CLEAN_CODE_AND_DESIGN_PATTERNS/07_Adapter_Pattern.go
// ============================================================================

import "fmt"

type ModernMailer interface {
	SendEmail(to, subject string)
}

type LegacySOAPMailer struct{}

func (LegacySOAPMailer) DispatchXML(xmlPayload string) {
	fmt.Println("Legacy SOAP sent:", xmlPayload)
}

type MailerAdapter struct{ legacy LegacySOAPMailer }

func (a MailerAdapter) SendEmail(to, subject string) {
	a.legacy.DispatchXML(fmt.Sprintf("<mail><to>%s</to><sub>%s</sub></mail>", to, subject))
}

func main() {
	var m ModernMailer = MailerAdapter{}
	m.SendEmail("dev@google.com", "Welcome")
}
