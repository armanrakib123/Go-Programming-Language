package testdoubles

type EmailSender interface {
	Send(to, body string)
}

// SpySender কতগুলো ইমেইল পাঠানো হয়েছে তা রেকর্ড করে রাখে।
type SpySender struct {
	SentCount int
	LastTo    string
}

func (s *SpySender) Send(to, _ string) {
	s.SentCount++
	s.LastTo = to
}
