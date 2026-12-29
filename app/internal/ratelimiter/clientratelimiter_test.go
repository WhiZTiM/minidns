package ratelimiter

import (
	"errors"
	"net/netip"
	"testing"
	"time"
)

// settableClock is only used by one goroutine.
type settableClock struct{ now time.Time }

func (c *settableClock) Now() time.Time { return c.now }

func newClientRateLimiter(t *testing.T, ratePerSec, burst uint32) *ClientRateLimiter {
	t.Helper()
	r, err := NewClientRateLimiter(ratePerSec, burst)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestClientRateLimiterWhoSharesALimit(t *testing.T) {
	for _, tt := range []struct {
		name, first, second string
		shared              bool
	}{
		{"same IPv4", "192.0.2.1", "192.0.2.1", true},
		{"other IPv4", "192.0.2.1", "192.0.2.2", false},
		{"IPv4 in IPv6 form", "192.0.2.1", "::ffff:192.0.2.1", true},
		{"other IPv4 in IPv6 form", "::ffff:192.0.2.1", "::ffff:192.0.2.2", false},
		{"same IPv6 /64", "2001:db8::1", "2001:db8::2", true},
		{"other IPv6 /64", "2001:db8::1", "2001:db8:0:1::1", false},
		{"IPv6 with a zone", "fe80::1%eth0", "fe80::1", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clock := &settableClock{now: time.Now()}
			r := newClientRateLimiter(t, 1, 1)
			if err := r.ConsumeOne(netip.MustParseAddr(tt.first), clock); err != nil {
				t.Fatal(err)
			}
			err := r.ConsumeOne(netip.MustParseAddr(tt.second), clock)
			if got := errors.Is(err, ErrRateLimitExceeded); got != tt.shared {
				t.Errorf("limited = %t (%v), want %t", got, err, tt.shared)
			}
		})
	}
}

func TestClientRateLimiterRecovers(t *testing.T) {
	clock := &settableClock{now: time.Now()}
	r := newClientRateLimiter(t, 10, 2)
	client := netip.MustParseAddr("192.0.2.1")
	for i, want := range []error{nil, nil, ErrRateLimitExceeded} {
		if err := r.ConsumeOne(client, clock); !errors.Is(err, want) {
			t.Fatalf("request %d: got %v, want %v", i, err, want)
		}
	}
	clock.now = clock.now.Add(100 * time.Millisecond)
	if err := r.ConsumeOne(client, clock); err != nil {
		t.Error(err)
	}
}

// Many forged addresses must neither use unbounded memory nor lift the limit of a client that keeps asking.
func TestClientRateLimiterManyClients(t *testing.T) {
	clock := &settableClock{now: time.Now()}
	r := newClientRateLimiter(t, 1, 1)
	busy := netip.MustParseAddr("192.0.2.1")
	if err := r.ConsumeOne(busy, clock); err != nil {
		t.Fatal(err)
	}
	forged := netip.MustParseAddr("198.18.0.0")
	for i := range 5 * maxRecentClients {
		forged = forged.Next()
		if err := r.ConsumeOne(forged, clock); err != nil {
			t.Fatal(err)
		}
		if i%1000 == 0 {
			if err := r.ConsumeOne(busy, clock); !errors.Is(err, ErrRateLimitExceeded) {
				t.Fatalf("after %d other clients: got %v", i, err)
			}
		}
		if len(r.recent) > maxRecentClients || len(r.older) > maxRecentClients {
			t.Fatalf("%d and %d clients kept", len(r.recent), len(r.older))
		}
	}
}

func TestNewClientRateLimiterInvalidLimit(t *testing.T) {
	if _, err := NewClientRateLimiter(0, 1); !errors.Is(err, ErrInvalidLimit) {
		t.Errorf("zero rate: %v", err)
	}
	if _, err := NewClientRateLimiter(1, 0); !errors.Is(err, ErrInvalidLimit) {
		t.Errorf("zero burst: %v", err)
	}
}
