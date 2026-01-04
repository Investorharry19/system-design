package main

import (
	"fmt"
	"time"

	ratelimiters "github.com/Investorharry19/system-design/rate_limiters"
)

func main() {

	bucket := ratelimiters.NewTokenBucket(10, 3) // capacity=5 tokens, refill=2 tokens/sec

	for i := 0; i < 100; i++ {
		if bucket.Allow() {
			fmt.Println("Request allowed:", i)
		} else {
			fmt.Println("Request rejected:", i)
		}
		time.Sleep(300 * time.Millisecond) // simulate requests every 300ms
	}
}
