package api

import "context"

// IdempotencyStore finds the write that was made with an Idempotency-Key, so that a retry is not applied twice.
//
// It only reads. The handler stores the key with the changeset, in the same transaction as the change, and has to look
// for the key once more there: two requests with the same key may arrive together.
type IdempotencyStore interface {
	// FindChangeset returns the ID of the changeset that user made with key. If it returns an error, the write is
	// refused, because it may have been applied already.
	FindChangeset(ctx context.Context, user, key string) (changeset string, isKnown bool, err error)
}

// forgetfulIdempotencyStore is a STUB: it knows no key, so A RETRY IS APPLIED TWICE. A lookup in the changesets of
// cluster.db will replace it. This is the one stub that lets requests through.
type forgetfulIdempotencyStore struct{}

func (forgetfulIdempotencyStore) FindChangeset(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}
