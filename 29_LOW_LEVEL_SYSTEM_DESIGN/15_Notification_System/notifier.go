package notifications

type Channel interface {
	Kind() string
	Deliver(userID, msg string) error
}

type Dispatcher struct {
	channels map[string]Channel
}

func NewDispatcher(chs ...Channel) *Dispatcher {
	m := make(map[string]Channel, len(chs))
	for _, c := range chs {
		m[c.Kind()] = c
	}
	return &Dispatcher{channels: m}
}

func (d *Dispatcher) Send(kind, userID, msg string) error {
	if ch, ok := d.channels[kind]; ok {
		return ch.Deliver(userID, msg)
	}
	return nil
}
