package cluster

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	messagesPath = "/cluster/v1/messages"

	// sendTimeout covers a new connection, the message and its reply. It leaves time to send another heartbeat
	// before a peer counts as unreachable.
	sendTimeout = 3 * time.Second
)

// Connection sends messages to one other node, as HTTP requests over TLS. The TCP connection stays open between
// messages, and is replaced by the next message when it fails.
type Connection struct {
	url    string
	client *http.Client
}

// newConnection prepares a connection to the node called name. It opens nothing until the first message.
func newConnection(name, addr string, tlsConfig *tls.Config) *Connection {
	tlsConfig = tlsConfig.Clone()
	tlsConfig.ServerName = name // The certificate must be for this node, whatever its address.

	return &Connection{
		url: "https://" + addr + messagesPath,
		client: &http.Client{
			// With a custom TLSClientConfig this speaks HTTP/1.1 only, which is intended: HTTP/2 keeps sending on a
			// dead connection unless it is told to ping, and a large message would hold up the others.
			Transport: &http.Transport{
				TLSClientConfig:     tlsConfig,
				MaxIdleConnsPerHost: 2,
				IdleConnTimeout:     30 * time.Second, // Shorter than the server's, which avoids sending on a closed one.
			},
			Timeout: sendTimeout,
		},
	}
}

// send delivers the message and returns the reply, or nil if there is none.
func (c *Connection) send(ctx context.Context, envelope MsgEnvelope) (json.RawMessage, error) {
	message, err := json.Marshal(envelope)
	if err != nil {
		return nil, err
	}

	if len(message) > maxMessageSize {
		return nil, fmt.Errorf("message of %d bytes is too large", len(message))
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(message))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", envelope.ID) // Lets the client repeat it if an open connection turns out dead.

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	reply, err := io.ReadAll(http.MaxBytesReader(nil, resp.Body, maxMessageSize))
	if err != nil {
		return nil, fmt.Errorf("read reply: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusOK:
		return reply, nil
	case http.StatusNoContent:
		return nil, nil
	default:
		return nil, fmt.Errorf("refused with %s: %.200q", resp.Status, bytes.TrimSpace(reply))
	}
}

func (c *Connection) close() {
	c.client.CloseIdleConnections()
}
