package ratelimiters

import (
	"sync"
	"time"
)

type SlidingWindowLog struct {
	limit      int
	windowSize time.Duration
	timestamps []time.Time
	mutex      sync.Mutex
}

func NewSlidingWindowLog(limit int, windowSize time.Duration) *SlidingWindowLog {
	return &SlidingWindowLog{
		limit:      limit,
		windowSize: windowSize,
		timestamps: []time.Time{},
	}
}

func (sw *SlidingWindowLog) Allow() bool {
	sw.mutex.Lock()
	defer sw.mutex.Unlock()

	now := time.Now()
	cutoff := now.Add(-sw.windowSize)

	// Remove old timestamps
	valid := sw.timestamps[:0]
	for _, ts := range sw.timestamps {
		if ts.After(cutoff) {
			valid = append(valid, ts)
		}
	}
	sw.timestamps = valid

	if len(sw.timestamps) >= sw.limit {
		return false
	}

	// Add current request
	sw.timestamps = append(sw.timestamps, now)
	return true
}
