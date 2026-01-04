package ratelimiters

import (
	"sync"
	"time"
)

// TokenBucket struct
type TokenBucket struct {
	capacity     int           // max tokens
	tokens       int           // current tokens
	fillInterval time.Duration // how often to add a token
	mutex        sync.Mutex
}

// NewTokenBucket creates a new bucket
func NewTokenBucket(capacity int, fillRate int) *TokenBucket {
	tb := &TokenBucket{
		capacity:     capacity,
		tokens:       capacity, // start full
		fillInterval: time.Second / time.Duration(fillRate),
	}

	// Start a goroutine to refill tokens
	go func() {
		ticker := time.NewTicker(tb.fillInterval)
		for range ticker.C {
			tb.mutex.Lock()
			if tb.tokens < tb.capacity {
				tb.tokens++
			}
			tb.mutex.Unlock()
		}
	}()

	return tb
}

// Allow checks if a request can proceed
func (tb *TokenBucket) Allow() bool {
	tb.mutex.Lock()
	defer tb.mutex.Unlock()

	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}
