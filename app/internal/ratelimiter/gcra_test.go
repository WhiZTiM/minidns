package ratelimiter

import (
	"errors"
	"testing"
	"time"
)

// interruptedClock runs interrupt once, just after reading the time. This stands for a goroutine that
// is paused inside Consume while others use the same limiter.
type interruptedClock struct {
	*fakeClock
	interrupt func()
}

func (c *interruptedClock) Now() time.Time {
	now := c.fakeClock.Now()
	if interrupt := c.interrupt; interrupt != nil {
		c.interrupt = nil
		interrupt()
	}
	return now
}

func newTestGCRA(t *testing.T) (*GCRARateLimiter, *fakeClock) {
	t.Helper()
	clock := &fakeClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	r, err := NewGCRARateLimiter(10, 5, clock)
	if err != nil {
		t.Fatal(err)
	}
	return r, clock
}

// Two requests that both see the last free slot must not both get it.
func TestGCRALastSlotIsUsedOnce(t *testing.T) {
	r, clock := newTestGCRA(t)
	if got := allowed(r, clock, 4); got != 4 {
		t.Fatalf("allowed %d, want 4", got)
	}
	var other error
	interrupted := &interruptedClock{clock, func() { other = r.ConsumeOne(clock) }}
	err := r.ConsumeOne(interrupted)
	if other != nil {
		t.Errorf("first request to finish: %v, want nil", other)
	}
	if !errors.Is(err, ErrRateLimitExceeded) {
		t.Errorf("interrupted request: %v, want %v", err, ErrRateLimitExceeded)
	}
}

// A paused request must not be rejected by comparing its old time with newer usage.
func TestGCRAPausedRequestIsNotRejectedByOldTime(t *testing.T) {
	r, clock := newTestGCRA(t)
	interrupted := &interruptedClock{clock, func() {
		clock.advance(time.Second)
		if got := allowed(r, clock, 4); got != 4 {
			t.Errorf("other requests allowed = %d, want 4", got)
		}
	}}
	if err := r.ConsumeOne(interrupted); err != nil {
		t.Errorf("interrupted request: %v, want nil: one slot was free", err)
	}
	if err := r.ConsumeOne(clock); !errors.Is(err, ErrRateLimitExceeded) {
		t.Errorf("request after the burst: %v, want %v", err, ErrRateLimitExceeded)
	}
}
