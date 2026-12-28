package ratelimiter

import (
	"errors"

	"github.com/WhiZTiM/minidns/app/internal/utl"
)

var ErrRateLimitExceeded = errors.New("rate limit exceeded")

type RateLimiter interface {
	ConsumeOne(clock utl.Clock) error
	Consume(n uint32, clock utl.Clock) error
}
