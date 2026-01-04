# Rate Limiters

### definition

I understand Rate limiters to be measures in form of algorithms used to control the amount of traffic sent by a client to a server in a system within a certain time period of time. 

### importance
- avoidance of denial of service attacks
- cut company cost when dealing with 3rd party APIs
- Reduces server overloads that can be caused by bots or user's misbihaviour


there are several rate limiting algorithms but one of the most common is the Token bucket. A token is an alogorithm that consists of a certain amount of tokens, a duration for refill, eash request made uses one token from the bucket and requests will only go through as long as theres token remaining in the bucket else a 429 response is sent back by the server indicating that too many request were made in a cerain amount of time. the Bucket refils within a period and overflows when the bucket if filled

 to create a new token bucket for a entery[can be a user id or ip address]

After creating a bucket for an entery, before a request is allowed we check  

### token bucket algorithm implemented in golang

```
type TokenBucket struct {
	capacity     int           // max tokens
	tokens       int           // current tokens
	fillInterval time.Duration // how often to add a token
	mutex        sync.Mutex
}
```
 the bucket struct defines the struct, it includes:
 - capacity: which indicates the largest amount of tokens a bucket can strore
 - tokens: the current amount of tokens in the bucket at a partucilar instance in time
 - fillInterval: the duration for refillling bucket with new tokens to replace used ones
 - mutxt: go's way of avoiding race conditions when altering token count and refilling token



 ```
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
 ```

```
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
``` 
### usage
A real life usage of token bucket in golang will be as middlewares in a monolith or microservice server. 
A map of keys[ userId or IP addresses ] to a pointer to an instance of a bucket will be created locally and the allow method called before the request goes through, if the bucket is empty, the request is rejected with a 429 error code else it is processed

```
func RateLimiter(key string , capacity , fillRate int , h *http) {
	buckets := map[string]*ratelimiters.TokenBucket{}
	bucket , ok := buckets[key]
	if ok && bucket.Allow() {
		reurn h.Next()
	} else if ok && !bucket.Allow() {
		return h.Status(429)
	}
	 else {
		buckets[key] = ratelimiters.NewTokenBucket(capacity, fillRate) 
		c.Next()
	}
}

```

