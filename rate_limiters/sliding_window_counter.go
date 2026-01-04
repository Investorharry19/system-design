package ratelimiters

import (
	"sync"
	"time"
)

type SlidingWindowCounter struct {
	limit        int
	windowSize   time.Duration
	currentCount int
	prevCount    int
	windowStart  time.Time
	mutex        sync.Mutex
}

func NewSlidingWindowCounter(limit int, windowSize time.Duration) *SlidingWindowCounter {
	return &SlidingWindowCounter{
		limit:       limit,
		windowSize:  windowSize,
		windowStart: time.Now(),
	}
}

func (sw *SlidingWindowCounter) Allow() bool {
	sw.mutex.Lock()
	defer sw.mutex.Unlock()

	now := time.Now()
	elapsed := now.Sub(sw.windowStart)

	// Move to next window if needed
	if elapsed >= sw.windowSize {
		sw.prevCount = sw.currentCount
		sw.currentCount = 0
		sw.windowStart = now
		elapsed = 0
	}

	// Calculate weighted count
	weight := float64(sw.windowSize-elapsed) / float64(sw.windowSize)
	estimated := float64(sw.currentCount) + float64(sw.prevCount)*weight

	if estimated >= float64(sw.limit) {
		return false
	}

	sw.currentCount++
	return true
}
