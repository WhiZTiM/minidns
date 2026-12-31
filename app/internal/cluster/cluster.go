// Package cluster connects this node to the other nodes of its cluster. Every node sends heartbeats and messages to
// every other node. There is no election yet, so no node becomes primary.
package cluster

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"os"
	"sync"
	"time"
)

const (
	defaultHeartbeatInterval = 2 * time.Second
	defaultMaxSilence        = 8 * time.Second

	// After a failed heartbeat, the delay before the next one doubles from the first to the last of these.
	firstRetryDelay = 500 * time.Millisecond
	maxRetryDelay   = 4 * time.Second

	// maxPeers makes a cluster of eight with this node.
	maxPeers = 7

	msgTypeHeartbeat = "heartbeat"
)

// Config describes this node and its peers.
type Config struct {
	NodeName string
	Addr     string            // To listen on, as host:port.
	Peers    map[string]string // The addresses of the other nodes, as host:port, by node name.

	// PEM files for TLS. A certificate must have the node's name as its only DNS name, and must be signed by the CA,
	// which signs for this cluster only.
	//
	// How nodes will prove that they belong to the cluster is not decided: RFC 0005 proposes a shared cluster key.
	// These files stand in until then.
	CertFile string
	KeyFile  string
	CAFile   string
}

// ClusterService keeps this node connected to its peers. Call [ClusterService.Listen], then [ClusterService.Run].
type ClusterService struct {
	config            Config
	logger            *slog.Logger
	members           *Members
	postOffice        *PostOffice
	server            *Server
	heartbeatInterval time.Duration
	maxSilence        time.Duration // After which a peer is unreachable.
}

// ClusterServiceOption configures a [ClusterService].
type ClusterServiceOption func(*ClusterService)

// WithLogger sets where the service logs. By default it does not log.
func WithLogger(logger *slog.Logger) ClusterServiceOption {
	return func(s *ClusterService) { s.logger = logger }
}

// NewClusterService returns a service for the node that config describes. It opens no ports and reads no files.
func NewClusterService(config Config, opts ...ClusterServiceOption) *ClusterService {
	s := &ClusterService{
		config:            config,
		logger:            slog.New(slog.DiscardHandler),
		heartbeatInterval: defaultHeartbeatInterval,
		maxSilence:        defaultMaxSilence,
	}

	for _, opt := range opts {
		opt(s)
	}

	s.members = newMembers(config.NodeName, config.Addr, config.Peers, s.logger)
	s.postOffice = newPostOffice(s.members, s.logger)
	s.postOffice.Handle(msgTypeHeartbeat, s.answerHeartbeat)

	s.server = newServer(s.postOffice, s.members, s.logger)
	return s
}

// Members returns what is known about the nodes.
func (s *ClusterService) Members() *Members { return s.members }

// PostOffice returns what sends and receives messages.
func (s *ClusterService) PostOffice() *PostOffice { return s.postOffice }

// Listen checks the configuration, reads the certificates and opens the port. Messages are answered once
// [ClusterService.Run] is called.
func (s *ClusterService) Listen() error {
	if err := s.config.check(); err != nil {
		return fmt.Errorf("cluster configuration: %w", err)
	}

	tlsConfig, err := s.config.loadTLS()
	if err != nil {
		return fmt.Errorf("cluster certificates: %w", err)
	}

	for name, addr := range s.config.Peers {
		s.postOffice.connections[name] = newConnection(name, addr, tlsConfig)
	}

	return s.server.listen(s.config.Addr, tlsConfig)
}

// Run stays in touch with the peers until ctx is done or the listener fails, then closes all connections. It
// returns nil after a clean shutdown. [ClusterService.Listen] must have succeeded.
func (s *ClusterService) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stopped := make(chan error, 1)
	go func() { stopped <- s.server.serve() }()
	s.logger.Info("listening", "protocol", "cluster", "address", s.server.listener.Addr().String(), "node", s.config.NodeName)

	s.members.setOwnState(NodeStateStandby)

	var heartbeats sync.WaitGroup
	for name := range s.config.Peers {
		heartbeats.Go(func() { s.keepInTouch(ctx, name) })
	}

	silenceCheck := time.NewTicker(s.heartbeatInterval / 2)
	defer silenceCheck.Stop()

	var err error
	for isRunning := true; isRunning; {
		select {
		case <-silenceCheck.C:
			s.members.markSilentPeers(s.maxSilence)
		case err = <-stopped:
			isRunning = false
		case <-ctx.Done():
			s.logger.Info("shutting down", "protocol", "cluster")
			isRunning = false
		}
	}

	cancel()
	heartbeats.Wait()

	for _, connection := range s.postOffice.connections {
		connection.close()
	}

	return errors.Join(err, s.server.shutdown())
}

// heartbeat is the body of a heartbeat, and of the answer to one.
type heartbeat struct {
	State NodeState `json:"state"`
}

// keepInTouch sends heartbeats to one peer until ctx is done. Each peer has its own goroutine, so that a slow one
// does not delay the others.
func (s *ClusterService) keepInTouch(ctx context.Context, peer string) {
	retryDelay := firstRetryDelay
	for {
		err := s.sendHeartbeat(ctx, peer)
		if ctx.Err() != nil {
			return
		}

		s.members.recordAttempt(peer, err)

		delay := s.heartbeatInterval
		if err != nil {
			s.logger.Debug("heartbeat failed", "node", peer, "error", err)
			delay = retryDelay/2 + rand.N(retryDelay/2) // Random, so that nodes do not all retry at the same moment.
			retryDelay = min(2*retryDelay, maxRetryDelay)
		} else {
			retryDelay = firstRetryDelay
		}

		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return
		}
	}
}

func (s *ClusterService) sendHeartbeat(ctx context.Context, peer string) error {
	reply, err := s.postOffice.SendOne(ctx, peer, msgTypeHeartbeat, heartbeat{State: s.members.Self().State})
	if err != nil {
		return err
	}

	return s.recordHeartbeat(peer, reply)
}

// answerHeartbeat replies with this node's own heartbeat. Two nodes therefore hear each other even if only one of
// them can open a connection.
func (s *ClusterService) answerHeartbeat(_ context.Context, from string, body json.RawMessage) (any, error) {
	if err := s.recordHeartbeat(from, body); err != nil {
		return nil, err
	}

	return heartbeat{State: s.members.Self().State}, nil
}

func (s *ClusterService) recordHeartbeat(from string, body json.RawMessage) error {
	var received heartbeat
	if err := json.Unmarshal(body, &received); err != nil {
		return fmt.Errorf("decode heartbeat: %w", err)
	}

	if received.State == "" {
		return errors.New("heartbeat without a state")
	}

	s.members.recordHeard(from, received.State)

	return nil
}

func (c Config) check() error {
	if c.NodeName == "" {
		return errors.New("this node has no name")
	}

	if len(c.Peers) > maxPeers {
		return fmt.Errorf("%d peers, but at most %d are supported", len(c.Peers), maxPeers)
	}

	for name, addr := range c.Peers {
		if name == "" || name == c.NodeName {
			return fmt.Errorf("peer name %q is empty or the name of this node", name)
		}

		if _, _, err := net.SplitHostPort(addr); err != nil {
			return fmt.Errorf("address of peer %s: %w", name, err)
		}
	}

	return nil
}

// loadTLS returns the TLS configuration for both ends of a connection. Each end must show a certificate of the
// cluster's CA.
func (c Config) loadTLS() (*tls.Config, error) {
	cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
	if err != nil {
		return nil, err
	}

	if name := certificateName(cert.Leaf); name != c.NodeName {
		return nil, fmt.Errorf("%s is for node %q, but this node is %q", c.CertFile, name, c.NodeName)
	}

	caPEM, err := os.ReadFile(c.CAFile)
	if err != nil {
		return nil, err
	}

	ca := x509.NewCertPool()
	if !ca.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("no certificate in %s", c.CAFile)
	}

	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      ca,
		ClientCAs:    ca,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS13,
	}, nil
}

// certificateName returns the name of the node that cert is for, or an empty string if it does not have exactly one.
func certificateName(cert *x509.Certificate) string {
	if len(cert.DNSNames) != 1 {
		return ""
	}

	return cert.DNSNames[0]
}
