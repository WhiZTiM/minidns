package ratelimiter

import (
	"net/netip"
	"sync"

	"github.com/WhiZTiM/minidns/app/internal/utl"
)

// maxRecentClients bounds the memory used, because the source address of a UDP query can be forged.
const maxRecentClients = 4096

// ClientRateLimiter limits each client on its own. An IPv4 client is one address. An IPv6 client is a /64,
// because a device can use any address in its network.
type ClientRateLimiter struct {
	ratePerSec uint32
	burst      uint32

	lock sync.Mutex
	// When recent is full it becomes older, and what was in older is forgotten. A client that is forgotten
	// starts again with a full burst.
	recent map[netip.Prefix]*GCRARateLimiter
	older  map[netip.Prefix]*GCRARateLimiter
}

// NewClientRateLimiter allows each client ratePerSec requests per second on average, and up to burst at once.
func NewClientRateLimiter(ratePerSec, burst uint32) (*ClientRateLimiter, error) {
	if err := checkLimit(ratePerSec, burst); err != nil {
		return nil, err
	}
	return &ClientRateLimiter{
		ratePerSec: ratePerSec,
		burst:      burst,
		recent:     make(map[netip.Prefix]*GCRARateLimiter),
	}, nil
}

// DefaultClientRateLimiter allows each client 100 requests per second, and up to 1000 at once. That is
// generous because many devices can share one address, for example behind another router.
func DefaultClientRateLimiter() *ClientRateLimiter {
	return &ClientRateLimiter{
		ratePerSec: 100,
		burst:      1000,
		recent:     make(map[netip.Prefix]*GCRARateLimiter),
	}
}

// ConsumeOne counts one request from client. It returns [ErrRateLimitExceeded] if client is over its limit.
func (r *ClientRateLimiter) ConsumeOne(client netip.Addr, clock utl.Clock) error {
	limiter, err := r.limiterFor(client, clock)
	if err != nil {
		return err
	}
	return limiter.ConsumeOne(clock)
}

func (r *ClientRateLimiter) limiterFor(client netip.Addr, clock utl.Clock) (*GCRARateLimiter, error) {
	client = client.Unmap()
	bits := 32
	if client.Is6() {
		bits = 64
	}
	key, err := client.Prefix(bits) // Also removes the zone.
	if err != nil {
		return nil, err
	}

	r.lock.Lock()
	defer r.lock.Unlock()
	if limiter, ok := r.recent[key]; ok {
		return limiter, nil
	}
	limiter, ok := r.older[key]
	if !ok {
		limiter, err = NewGCRARateLimiter(r.ratePerSec, r.burst, clock)
		if err != nil {
			return nil, err
		}
	}
	if len(r.recent) >= maxRecentClients {
		r.older = r.recent
		r.recent = make(map[netip.Prefix]*GCRARateLimiter)
	}
	r.recent[key] = limiter
	return limiter, nil
}
