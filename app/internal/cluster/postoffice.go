package cluster

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
)

// MsgHandler handles a message from another node, and may return a reply, which is sent as JSON. from is
// authenticated. The body is not: it is whatever that node sent.
type MsgHandler func(ctx context.Context, from string, body json.RawMessage) (reply any, err error)

// PostOffice sends messages to other nodes, and hands the messages that arrive to their handlers.
type PostOffice struct {
	members     *Members
	connections map[string]*Connection // By node name.
	handlers    map[string]MsgHandler  // By message type.
	seen        seenMessages
	logger      *slog.Logger
}

func newPostOffice(members *Members, logger *slog.Logger) *PostOffice {
	return &PostOffice{
		members:     members,
		connections: make(map[string]*Connection),
		handlers:    make(map[string]MsgHandler),
		seen:        seenMessages{known: make(map[messageKey]bool)},
		logger:      logger,
	}
}

// Handle sets the handler for a message type. Call it before [ClusterService.Run].
func (p *PostOffice) Handle(msgType string, handler MsgHandler) {
	p.handlers[msgType] = handler
}

// SendOne sends a message to one node and returns its reply. The reply is nil if there is none, for example
// because the node is older and does not know the type.
func (p *PostOffice) SendOne(ctx context.Context, to, msgType string, body any) (json.RawMessage, error) {
	envelope, err := p.newEnvelope(msgType, body)
	if err != nil {
		return nil, err
	}

	return p.deliver(ctx, to, envelope)
}

// SendAll sends a message to every other node at the same time, and waits for all of them. The error names each
// node that did not take it. Replies are dropped.
func (p *PostOffice) SendAll(ctx context.Context, msgType string, body any) error {
	envelope, err := p.newEnvelope(msgType, body)
	if err != nil {
		return err
	}

	var (
		wait sync.WaitGroup
		lock sync.Mutex
		errs []error
	)
	for name := range p.connections {
		wait.Go(func() {
			if _, err := p.deliver(ctx, name, envelope); err != nil {
				lock.Lock()
				defer lock.Unlock()

				errs = append(errs, err)
			}
		})
	}

	wait.Wait()

	return errors.Join(errs...)
}

func (p *PostOffice) newEnvelope(msgType string, body any) (MsgEnvelope, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return MsgEnvelope{}, fmt.Errorf("encode %s message: %w", msgType, err)
	}

	return MsgEnvelope{
		Version: envelopeVersion,
		ID:      rand.Text(),
		From:    p.members.Self().Name,
		Type:    msgType,
		Body:    encoded,
	}, nil
}

func (p *PostOffice) deliver(ctx context.Context, to string, envelope MsgEnvelope) (json.RawMessage, error) {
	connection, ok := p.connections[to]
	if !ok {
		return nil, fmt.Errorf("send to %s: not a member of the cluster", to)
	}

	reply, err := connection.send(ctx, envelope)
	if err != nil {
		return nil, fmt.Errorf("send to %s: %w", to, err)
	}

	return reply, nil
}

// receive handles a message that sender delivered. The reply is nil if there is none.
func (p *PostOffice) receive(ctx context.Context, sender string, envelope MsgEnvelope) (any, error) {
	if !envelope.isValid() {
		return nil, errBadEnvelope
	}

	if err := envelope.checkRoute(sender, p.members.Self().Name); err != nil {
		return nil, err
	}

	// A relay could claim any writer, and handlers rely on an authenticated one.
	if len(envelope.Via) > 0 {
		return nil, errRelayed
	}

	if p.seen.isRepeated(envelope) {
		return nil, nil
	}

	handler, ok := p.handlers[envelope.Type]
	if !ok {
		p.logger.Debug("message of unknown type ignored", "node", sender, "type", envelope.Type)
		return nil, nil
	}

	return handler(ctx, sender, envelope.Body)
}
