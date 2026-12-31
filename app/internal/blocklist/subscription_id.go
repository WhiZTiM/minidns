package blocklist

import (
	"crypto/sha256"
	"encoding/hex"
)

const subscriptionIDSize = 16

// SubscriptionID identifies a list in a compiled file: the first 16 bytes of the SHA-256 hash of its URL. It
// needs no number in the configuration that could be used again for another list.
type SubscriptionID [subscriptionIDSize]byte

// NewSubscriptionID hashes url exactly as it is written, so a changed URL is another subscription.
func NewSubscriptionID(url string) SubscriptionID {
	hash := sha256.Sum256([]byte(url))
	return SubscriptionID(hash[:subscriptionIDSize])
}

// String is safe to log, unlike the URL, which may contain a token.
func (id SubscriptionID) String() string {
	return hex.EncodeToString(id[:])
}
