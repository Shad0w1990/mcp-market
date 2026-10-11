package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestLimiter_AcquireAndRelease(t *testing.T) {
	limiter := NewLimiter(10, 2, 2)
	ctx := context.Background()

	release1, err := limiter.Acquire(ctx)
	if err != nil {
		t.Fatalf("unexpected error on acquire 1: %v", err)
	}
	defer release1()

	release2, err := limiter.Acquire(ctx)
	if err != nil {
		t.Fatalf("unexpected error on acquire 2: %v", err)
	}
	defer release2()
}

func TestLimiter_ContextCanceled(t *testing.T) {
	// Create limiter with very slow rate and 0 initial tokens
	limiter := NewLimiter(0.1, 1, 1)
	ctx := context.Background()

	// Consume the single burst token
	release, err := limiter.Acquire(ctx)
	if err != nil {
		t.Fatalf("failed first acquire: %v", err)
	}

	// Try acquiring second token with a short timeout
	timeoutCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err = limiter.Acquire(timeoutCtx)
	if err == nil {
		t.Fatalf("expected timeout/cancellation error, got nil")
	}

	release()
}

func TestLimiter_ConcurrencyLimit(t *testing.T) {
	limiter := NewLimiter(100, 10, 1) // max 1 concurrent

	release1, err := limiter.Acquire(context.Background())
	if err != nil {
		t.Fatalf("failed first acquire: %v", err)
	}

	timeoutCtx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err = limiter.Acquire(timeoutCtx)
	if err == nil {
		t.Fatalf("expected concurrency block timeout, got nil")
	}

	release1()

	// Now should acquire immediately
	release2, err := limiter.Acquire(context.Background())
	if err != nil {
		t.Fatalf("failed acquire after release: %v", err)
	}
	release2()
}
