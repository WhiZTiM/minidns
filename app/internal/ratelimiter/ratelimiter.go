package ratelimiter

import (
	"errors"

	"github.com/WhiZTiM/minidns/app/internal/utl"
)

var (
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
	ErrInvalidLimit      = errors.New("rate and burst must be at least 1")
)

type RateLimiter interface {
	ConsumeOne(clock utl.Clock) error
	Consume(n uint32, clock utl.Clock) error
}

// checkLimit rejects a zero rate or burst, which would block every request.
func checkLimit(ratePerSec, burst uint32) error {
	if ratePerSec == 0 || burst == 0 {
		return ErrInvalidLimit
	}
	return nil
}
