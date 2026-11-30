package rabbitmqdemo

import "strings"

// MatchTopic RabbitMQ-এর Topic Exchange routing key (`*` = এক শব্দ, `#` = ০ বা ততোধিক শব্দ) ম্যাচ করে।
func MatchTopic(pattern, key string) bool {
	pParts := strings.Split(pattern, ".")
	kParts := strings.Split(key, ".")
	return match(pParts, kParts)
}

func match(p, k []string) bool {
	if len(p) == 0 && len(k) == 0 {
		return true
	}
	if len(p) > 0 && p[0] == "#" {
		if match(p[1:], k) {
			return true
		}
		return len(k) > 0 && match(p, k[1:])
	}
	if len(p) == 0 || len(k) == 0 {
		return false
	}
	if p[0] == "*" || p[0] == k[0] {
		return match(p[1:], k[1:])
	}
	return false
}
