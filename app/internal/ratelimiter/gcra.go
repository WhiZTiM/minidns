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
	start    time.Time // because golang api doesn't expose high precision nanasec without time.Sub(xxx)
}

func NewGCRARateLimiter(ratePerSec, burstRequestPerSec uint32, clock utl.Clock) *GCRARateLimiter {
	interval := int64(time.Second) / int64(ratePerSec)
	window := int64(burstRequestPerSec) * interval
	return &GCRARateLimiter{
		interval: interval,
		window:   window,
		start:    clock.Now(),
	}
}

func (r *GCRARateLimiter) ConsumeOne(clock utl.Clock) error {
	return r.Consume(1, clock)
}

func (r *GCRARateLimiter) Consume(n uint32, clock utl.Clock) error {
	for {
		now := int64(clock.Now().Sub(r.start))
		tat := r.tat.Load()

		nextTat := max(tat, now) + int64(n)*r.interval
		if nextTat-now > r.window {
			if r.tat.CompareAndSwap(tat, tat) {
				return ErrRateLimitExceeded
			}
			continue
		}

		if r.tat.CompareAndSwap(tat, nextTat) {
			return nil
		}
	}
}
