package cluster

import (
	"cmp"
	"log/slog"
	"slices"
	"sync"
	"time"
)

// NodeState is what a node says about itself. Whether this node can reach it is separate, see [Node].
type NodeState string

const (
	NodeStateStarting   NodeState = "starting"
	NodeStatePrimary    NodeState = "primary"
	NodeStateStandby    NodeState = "standby"
	NodeStateElecting   NodeState = "electing"
	NodeStateTakingOver NodeState = "taking_over"
	NodeStateHalted     NodeState = "halted"
)

// Node is what this node knows about a member of the cluster.
type Node struct {
	Name        string
	Addr        string
	State       NodeState // As it last reported. Empty if it was never heard.
	StateAt     time.Time // When State last changed.
	IsReachable bool      // It was heard recently, whichever of the two nodes opened the connection.
	LastHeardAt time.Time
	LastError   string // Of the last attempt to send it a heartbeat. Empty if that worked.
}

// Members keeps the state of this node and of its peers.
type Members struct {
	lock      sync.Mutex
	self      Node
	peers     map[string]*Node // The keys do not change after the start.
	startedAt time.Time
	silent    map[string]bool // Peers that were logged as unreachable, so that it is logged once.
	logger    *slog.Logger
}

func newMembers(name, addr string, peerAddrs map[string]string, logger *slog.Logger) *Members {
	now := time.Now()
	m := &Members{
		self: Node{
			Name:        name,
			Addr:        addr,
			State:       NodeStateStarting,
			StateAt:     now,
			IsReachable: true,
			LastHeardAt: now,
		},
		peers:     make(map[string]*Node),
		startedAt: now,
		silent:    make(map[string]bool),
		logger:    logger,
	}

	for peerName, peerAddr := range peerAddrs {
		m.peers[peerName] = &Node{
			Name: peerName,
			Addr: peerAddr,
		}
	}

	return m
}

// Self returns this node.
func (m *Members) Self() Node {
	m.lock.Lock()
	defer m.lock.Unlock()
	return m.self
}

// Peers returns a copy of the other nodes, sorted by name.
func (m *Members) Peers() []Node {
	m.lock.Lock()
	defer m.lock.Unlock()

	nodes := make([]Node, 0, len(m.peers))
	for _, node := range m.peers {
		nodes = append(nodes, *node)
	}

	slices.SortFunc(nodes, func(a, b Node) int { return cmp.Compare(a.Name, b.Name) })
	return nodes
}

// IsPeer reports whether name is another node of this cluster.
func (m *Members) IsPeer(name string) bool {
	_, ok := m.peers[name]
	return ok
}

func (m *Members) setOwnState(state NodeState) {
	m.lock.Lock()
	defer m.lock.Unlock()

	m.self.State = state
	m.self.StateAt = time.Now()
}

// recordHeard notes that a heartbeat of a peer arrived, as a request or as an answer.
func (m *Members) recordHeard(name string, state NodeState) {
	m.lock.Lock()
	defer m.lock.Unlock()

	node, ok := m.peers[name]
	if !ok {
		return
	}

	now := time.Now()
	node.LastHeardAt = now
	if node.State != state {
		node.State = state
		node.StateAt = now
	}

	if !node.IsReachable {
		node.IsReachable = true
		m.silent[name] = false
		m.logger.Info("node is reachable", "node", name, "address", node.Addr)
	}
}

// recordAttempt notes whether a heartbeat could be sent to a peer. A failure does not make the peer unreachable:
// silence does, and the peer may still reach this node.
func (m *Members) recordAttempt(name string, err error) {
	m.lock.Lock()
	defer m.lock.Unlock()

	node, ok := m.peers[name]
	if !ok {
		return
	}

	node.LastError = ""
	if err != nil {
		node.LastError = err.Error()
	}
}

// markSilentPeers makes every peer unreachable that was not heard for longer than maxSilence.
func (m *Members) markSilentPeers(maxSilence time.Duration) {
	m.lock.Lock()
	defer m.lock.Unlock()

	for name, node := range m.peers {
		heardAt := node.LastHeardAt
		if heardAt.IsZero() {
			heardAt = m.startedAt
		}

		if m.silent[name] || time.Since(heardAt) <= maxSilence {
			continue
		}

		node.IsReachable = false
		m.silent[name] = true
		m.logger.Warn("node is unreachable", "node", name, "address", node.Addr, "error", node.LastError)
	}
}
