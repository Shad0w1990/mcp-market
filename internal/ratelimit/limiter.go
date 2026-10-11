package ratelimit

import (
	"context"
	"errors"
	"sync"
	"time"
)

var (
	ErrContextCanceled = errors.New("rate limiter: request context canceled while waiting for token")
)

// Limiter controls request rate and maximum concurrent in-flight requests.
type Limiter struct {
	mu         sync.Mutex
	rate       float64       // Tokens added per second
	capacity   float64       // Maximum tokens
	tokens     float64       // Current available tokens
	lastRefill time.Time     // Last time tokens were refilled
	semaphore  chan struct{} // Limits concurrent in-flight requests
}

// NewLimiter creates a Token Bucket rate limiter.
// - rps: requests allowed per second
// - burst: maximum burst capacity
// - maxConcurrent: maximum concurrent requests executing at the same time
func NewLimiter(rps float64, burst int, maxConcurrent int) *Limiter {
	if rps <= 0 {
		rps = 2.0
	}
	if burst <= 0 {
		burst = 4
	}
	if maxConcurrent <= 0 {
		maxConcurrent = 5
	}

	return &Limiter{
		rate:       rps,
		capacity:   float64(burst),
		tokens:     float64(burst),
		lastRefill: time.Now(),
		semaphore:  make(chan struct{}, maxConcurrent),
	}
}

// Acquire waits for an available token according to the rate limit and consumes it.
// It also acquires a slot from the concurrency semaphore.
// The caller MUST call the returned release function when the request completes.
func (l *Limiter) Acquire(ctx context.Context) (func(), error) {
	// 1. Acquire concurrency slot
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case l.semaphore <- struct{}{}:
	}

	// 2. Acquire token bucket token
	for {
		l.mu.Lock()
		now := time.Now()
		elapsed := now.Sub(l.lastRefill).Seconds()
		l.tokens = min(l.capacity, l.tokens+elapsed*l.rate)
		l.lastRefill = now

		if l.tokens >= 1.0 {
			l.tokens -= 1.0
			l.mu.Unlock()
			break
		}

		// Calculate wait time for the next token
		needed := 1.0 - l.tokens
		waitTime := time.Duration((needed / l.rate) * float64(time.Second))
		l.mu.Unlock()

		select {
		case <-ctx.Done():
			// Release semaphore slot on failure
			<-l.semaphore
			return nil, ctx.Err()
		case <-time.After(waitTime):
		}
	}

	release := func() {
		<-l.semaphore
	}
	return release, nil
}
