package limiter

import (
	"sync"
	"time"
)

type Bucket struct {
	Tokens    float64
	LastRefil time.Time
}

type RateLimiter struct {
	capacity  float64
	refilrate float64
	buckets   map[string]*Bucket
	mu        sync.Mutex
}

func NewRateLimiter(capacity, refilrate float64) *RateLimiter {
	return &RateLimiter{
		capacity:  capacity,
		refilrate: refilrate,
		buckets:   make(map[string]*Bucket),
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	bucket, exists := rl.buckets[key]

	if !exists {
		rl.buckets[key] = &Bucket{
			Tokens:    rl.capacity - 1,
			LastRefil: now,
		}

		return true
	}

	elapsed := now.Sub(bucket.LastRefil).Seconds()
	bucket.Tokens = elapsed * rl.refilrate

	if bucket.Tokens > rl.capacity {
		bucket.Tokens = rl.capacity
	}
	bucket.LastRefil = now
	if bucket.Tokens < 1 {
		return false

	}

	bucket.Tokens -= 1
	return true

}
