package cluster

import (
	"encoding/json"
	"errors"
	"sync"
)

const (
	// envelopeVersion changes only when older nodes could misread a message. They ignore new fields and types.
	envelopeVersion = 1

	// maxMessageSize is for the whole envelope, and for a reply.
	maxMessageSize = 1 << 20

	maxIDLength = 64

	// maxSeenMessages is how many message IDs are remembered, to handle a repeated message once.
	maxSeenMessages = 4096
)

var errBadEnvelope = errors.New("malformed envelope")

// MsgEnvelope carries one message between nodes, as JSON.
type MsgEnvelope struct {
	Version int             `json:"v"`
	ID      string          `json:"id"`
	From    string          `json:"from"` // The node that wrote the message.
	Type    string          `json:"type"`
	Hops    int             `json:"hops,omitempty"` // How often it may still be passed on. Nothing is passed on yet.
	Body    json.RawMessage `json:"body,omitempty"`
}

func (e MsgEnvelope) isValid() bool {
	return e.Version == envelopeVersion && e.ID != "" && len(e.ID) <= maxIDLength && e.From != "" && e.Type != ""
}

// seenMessages remembers the last [maxSeenMessages] messages.
type seenMessages struct {
	lock   sync.Mutex
	known  map[messageKey]bool
	recent [maxSeenMessages]messageKey // A ring, to forget the oldest first.
	next   int
}

// messageKey includes the sender, so that a node cannot suppress the messages of another by using their IDs.
type messageKey struct {
	from, id string
}

// isRepeated reports whether the message was seen before, and remembers it.
func (s *seenMessages) isRepeated(envelope MsgEnvelope) bool {
	key := messageKey{envelope.From, envelope.ID}

	s.lock.Lock()
	defer s.lock.Unlock()

	if s.known[key] {
		return true
	}

	delete(s.known, s.recent[s.next])
	s.known[key] = true
	s.recent[s.next] = key
	s.next = (s.next + 1) % len(s.recent)

	return false
}
