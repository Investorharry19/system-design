package ratelimiters

import (
	"sync"
	"time"
)

type FixedWindow struct {
	limit       int
	windowSize  time.Duration
	count       int
	windowStart time.Time
	mutex       sync.Mutex
}

func NewFixedWindow(limit int, windowSize time.Duration) *FixedWindow {
	return &FixedWindow{
		limit:       limit,
		windowSize:  windowSize,
		windowStart: time.Now(),
	}
}

func (fw *FixedWindow) Allow() bool {
	fw.mutex.Lock()
	defer fw.mutex.Unlock()

	now := time.Now()

	if now.Sub(fw.windowStart) >= fw.windowSize {
		// reset window
		fw.windowStart = now
		fw.count = 0
	}

	if fw.count >= fw.limit {
		return false
	}

	fw.count++
	return true
}
