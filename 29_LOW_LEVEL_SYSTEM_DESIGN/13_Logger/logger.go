package asynclogger

import "sync"

type Logger struct {
	ch   chan string
	wg   sync.WaitGroup
	mu   sync.Mutex
	logs []string
}

func New(bufSize int) *Logger {
	l := &Logger{ch: make(chan string, bufSize)}
	l.wg.Add(1)
	go func() {
		defer l.wg.Done()
		for msg := range l.ch {
			l.mu.Lock()
			l.logs = append(l.logs, msg)
			l.mu.Unlock()
		}
	}()
	return l
}

func (l *Logger) Info(msg string) { l.ch <- msg }

func (l *Logger) Close() []string {
	close(l.ch)
	l.wg.Wait()
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.logs...)
}
