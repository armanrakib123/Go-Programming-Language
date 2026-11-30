package stacks

// IsValidParentheses — O(n) Time, O(n) Space
func IsValidParentheses(s string) bool {
	pairs := map[byte]byte{')': '(', ']': '[', '}': '{'}
	var st []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if open, isClose := pairs[c]; isClose {
			if len(st) == 0 || st[len(st)-1] != open {
				return false
			}
			st = st[:len(st)-1]
		} else {
			st = append(st, c)
		}
	}
	return len(st) == 0
}

// MinStack প্রতিটি অবস্থায় O(1) সময়ে ন্যূনতম মান রিটার্ন করে।
type MinStack struct {
	vals []int
	mins []int
}

func (m *MinStack) Push(x int) {
	m.vals = append(m.vals, x)
	if len(m.mins) == 0 || x <= m.mins[len(m.mins)-1] {
		m.mins = append(m.mins, x)
	} else {
		m.mins = append(m.mins, m.mins[len(m.mins)-1])
	}
}

func (m *MinStack) Pop() {
	m.vals = m.vals[:len(m.vals)-1]
	m.mins = m.mins[:len(m.mins)-1]
}

func (m *MinStack) GetMin() int { return m.mins[len(m.mins)-1] }
