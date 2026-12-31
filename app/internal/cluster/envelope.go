package cluster

import (
	"encoding/json"
	"errors"
	"slices"
	"sync"
)

const (
	// envelopeVersion changes only when older nodes could misread a message. They ignore new fields and types.
	envelopeVersion = 1

	// maxMessageSize is for the whole envelope, and for a reply.
	maxMessageSize = 1 << 20

	maxIDLength = 64

	// maxRelays is enough to cross a cluster of eight nodes, the most that RFC 0005 allows, one by one.
	maxRelays = 6

	// maxSeenMessages is how many message IDs are remembered, to handle a repeated message once.
	maxSeenMessages = 4096
)

var (
	errBadEnvelope = errors.New("malformed envelope")
	errBadRoute    = errors.New("message has a wrong route")
	errRelayed     = errors.New("relayed messages are not supported")
)

// MsgEnvelope carries one message between nodes, as JSON.
type MsgEnvelope struct {
	Version int             `json:"v"`
	ID      string          `json:"id"`
	From    string          `json:"from"` // The node that wrote the message.
	Type    string          `json:"type"`
	Body    json.RawMessage `json:"body,omitempty"`

	// Via names the nodes that passed the message on, in order. It is empty if the message came directly from
	// its writer. Only the last name can be checked, against the TLS certificate, so do not base permissions on
	// the others. Nothing is passed on yet.
	Via []string `json:"via,omitempty"`
}

func (e MsgEnvelope) isValid() bool {
	return e.Version == envelopeVersion && e.ID != "" && len(e.ID) <= maxIDLength && e.From != "" && e.Type != ""
}

// checkRoute returns an error unless sender is the last node on the route, and self is not on it yet.
func (e MsgEnvelope) checkRoute(sender, self string) error {
	last := e.From
	if len(e.Via) > 0 {
		last = e.Via[len(e.Via)-1]
	}

	if last != sender || len(e.Via) > maxRelays || e.From == self || slices.Contains(e.Via, self) {
		return errBadRoute
	}

	return nil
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
