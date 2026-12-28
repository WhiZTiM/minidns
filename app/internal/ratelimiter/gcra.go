package ratelimiter

import (
	"sync/atomic"
	"time"

	"github.com/WhiZTiM/minidns/app/internal/utl"
)

// GCRARateLimiter implements a smaller cache friendly ratelimiter supporting fast concurrent access.
type GCRARateLimiter struct {
	interval int64 // ns per query: 1s / rate
	window   int64 // burst * interval
	tat      atomic.Int64
	start    time.Time // tat counts from here, so that changes to the system clock do not affect it
}

// NewGCRARateLimiter allows ratePerSec requests per second on average, and up to burst at once.
func NewGCRARateLimiter(ratePerSec, burst uint32, clock utl.Clock) (*GCRARateLimiter, error) {
	if err := checkLimit(ratePerSec, burst); err != nil {
		return nil, err
	}
	interval := int64(time.Second) / int64(ratePerSec)
	window := int64(burst) * interval
	return &GCRARateLimiter{
		interval: interval,
		window:   window,
		start:    clock.Now(),
	}, nil
}

func (r *GCRARateLimiter) ConsumeOne(clock utl.Clock) error {
	return r.Consume(1, clock)
}

func (r *GCRARateLimiter) Consume(n uint32, clock utl.Clock) error {
	for {
		tat := r.tat.Load()
		now := int64(clock.Now().Sub(r.start))

		nextTat := max(tat, now) + int64(n)*r.interval
		if nextTat-now > r.window {
			return ErrRateLimitExceeded
		}

		if r.tat.CompareAndSwap(tat, nextTat) {
			return nil
		}
	}
}
