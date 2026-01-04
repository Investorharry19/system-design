package ratelimiters

import (
	"fmt"
	"time"
)

// LeakyBucket struct
type LeakyBucket struct {
	capacity int
	queue    chan struct{}
}

// NewLeakyBucket creates a new bucket
func NewLeakyBucket(capacity int, leakRate int) *LeakyBucket {
	lb := &LeakyBucket{
		capacity: capacity,
		queue:    make(chan struct{}, capacity),
	}

	// Leak requests at a fixed rate
	go func() {
		ticker := time.NewTicker(time.Second / time.Duration(leakRate))
		for range ticker.C {
			select {
			case <-lb.queue:
				fmt.Println("Processed request")
			default:
				// nothing to leak
			}
		}
	}()

	return lb
}

// Allow tries to add a request
func (lb *LeakyBucket) Allow() bool {
	select {
	case lb.queue <- struct{}{}:
		return true
	default:
		// bucket full
		return false
	}
}
