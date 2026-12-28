package ratelimiter

import (
	"errors"
	"sync"
	"time"

	"github.com/WhiZTiM/minidns/app/internal/utl"
)

// TokenBucketRateLimiter is a token bucket rate limiter used to support spiky traffic
// of DNS requests. For both upstream resolvers and downstream clients.
type TokenBucketRateLimiter struct {
	maxTokens        float32
	refillRatePerSec uint32
	tokens           float32
	lastRefill       time.Time
	lock             sync.Mutex
}

// NewTokenBucketRateLimiter returns a full bucket of maxTokens, refilled at refillRatePerSec.
func NewTokenBucketRateLimiter(refillRatePerSec, maxTokens uint32, clock utl.Clock) (*TokenBucketRateLimiter, error) {
	if err := checkLimit(refillRatePerSec, maxTokens); err != nil {
		return nil, err
	}
	return &TokenBucketRateLimiter{
		refillRatePerSec: refillRatePerSec,
		maxTokens:        float32(maxTokens),
		tokens:           float32(maxTokens),
		lastRefill:       clock.Now(),
	}, nil
}

func (r *TokenBucketRateLimiter) ConsumeOne(clock utl.Clock) error {
	return r.Consume(1, clock)
}

func (r *TokenBucketRateLimiter) Consume(n uint32, clock utl.Clock) error {
	r.lock.Lock()
	defer r.lock.Unlock()

	if err := r.refill(clock.Now()); err != nil {
		return err
	}
	fn := float32(n)
	if fn > r.tokens {
		return ErrRateLimitExceeded
	}
	r.tokens -= fn
	return nil
}

func (r *TokenBucketRateLimiter) refill(now time.Time) error {
	span := now.Sub(r.lastRefill)
	if span < 0 {
		// If this is ever thrown, then the time provider we are using is not monotonic.
		return errors.New("expected a monotonic clock, clock moved backwards")
	}
	r.tokens += float32(span.Seconds()) * float32(r.refillRatePerSec)
	if r.tokens > r.maxTokens {
		r.tokens = r.maxTokens
	}
	r.lastRefill = now
	return nil
}
