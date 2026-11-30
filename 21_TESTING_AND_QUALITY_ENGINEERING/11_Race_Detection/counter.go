package racedetection

import "sync/atomic"

type SafeCounter struct {
	n atomic.Int64
}

func (c *SafeCounter) Inc()        { c.n.Add(1) }
func (c *SafeCounter) Value() int64 { return c.n.Load() }
