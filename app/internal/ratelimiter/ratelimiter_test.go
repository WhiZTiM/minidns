package ratelimiter

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/WhiZTiM/minidns/app/internal/utl"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

func (c *fakeClock) advance(d time.Duration) { c.now = c.now.Add(d) }

var constructors = map[string]func(rate, burst uint32, clock utl.Clock) (RateLimiter, error){
	"gcra": func(rate, burst uint32, clock utl.Clock) (RateLimiter, error) {
		return NewGCRARateLimiter(rate, burst, clock)
	},
	"token bucket": func(rate, burst uint32, clock utl.Clock) (RateLimiter, error) {
		return NewTokenBucketRateLimiter(rate, burst, clock)
	},
}

// forEach runs a test against every limiter, with a rate of 10 per second and a burst of 5.
func forEach(t *testing.T, test func(t *testing.T, r RateLimiter, clock *fakeClock)) {
	for name, construct := range constructors {
		t.Run(name, func(t *testing.T) {
			// Start late in a second, to catch arithmetic that wraps at the next one.
			clock := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 990e6, time.UTC)}
			r, err := construct(10, 5, clock)
			if err != nil {
				t.Fatal(err)
			}
			test(t, r, clock)
		})
	}
}

// allowed makes requests at one instant and returns how many were allowed.
func allowed(r RateLimiter, clock utl.Clock, requests int) int {
	var n int
	for range requests {
		if r.ConsumeOne(clock) == nil {
			n++
		}
	}
	return n
}

func TestBurst(t *testing.T) {
	forEach(t, func(t *testing.T, r RateLimiter, clock *fakeClock) {
		if got := allowed(r, clock, 1000); got != 5 {
			t.Errorf("new limiter allowed %d, want 5", got)
		}
		clock.advance(100 * 24 * time.Hour)
		if got := allowed(r, clock, 1000); got != 5 {
			t.Errorf("after a long idle time, allowed %d, want 5", got)
		}
	})
}

func TestSustainedRate(t *testing.T) {
	forEach(t, func(t *testing.T, r RateLimiter, clock *fakeClock) {
		allowed(r, clock, 5)
		var got int
		for range 60 * 20 { // Twice the rate, for a minute.
			clock.advance(50 * time.Millisecond)
			got += allowed(r, clock, 1)
		}
		if got < 599 || got > 601 {
			t.Errorf("allowed %d in 60s, want 600", got)
		}
	})
}

func TestRejectedRequestsAreFree(t *testing.T) {
	forEach(t, func(t *testing.T, r RateLimiter, clock *fakeClock) {
		if err := r.Consume(6, clock); !errors.Is(err, ErrRateLimitExceeded) {
			t.Errorf("Consume(6) = %v, want %v", err, ErrRateLimitExceeded)
		}
		if err := r.Consume(5, clock); err != nil {
			t.Errorf("Consume(5) = %v, want nil", err)
		}
	})
}

func TestConcurrentUse(t *testing.T) {
	forEach(t, func(t *testing.T, r RateLimiter, clock *fakeClock) {
		var wg sync.WaitGroup
		var got atomic.Int64
		for range 100 {
			wg.Go(func() { got.Add(int64(allowed(r, clock, 10))) })
		}
		wg.Wait()
		if got.Load() != 5 {
			t.Errorf("allowed %d, want 5", got.Load())
		}
	})
}

func TestInvalidLimits(t *testing.T) {
	for name, construct := range constructors {
		t.Run(name, func(t *testing.T) {
			for _, limit := range [][2]uint32{{0, 5}, {10, 0}, {0, 0}} {
				if _, err := construct(limit[0], limit[1], &fakeClock{}); !errors.Is(err, ErrInvalidLimit) {
					t.Errorf("rate %d, burst %d: error = %v, want %v", limit[0], limit[1], err, ErrInvalidLimit)
				}
			}
		})
	}
}

func TestClockStartingAtZero(t *testing.T) {
	for name, construct := range constructors {
		t.Run(name, func(t *testing.T) {
			clock := &fakeClock{}
			r, err := construct(10, 5, clock)
			if err != nil {
				t.Fatal(err)
			}
			if got := allowed(r, clock, 10); got != 5 {
				t.Errorf("allowed %d, want 5", got)
			}
		})
	}
}
