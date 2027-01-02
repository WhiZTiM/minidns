package resolver

import (
	"log/slog"
	"sync"
)

// failuresUntilDown is how many queries in a row a server must fail to answer before the log says so. A single lost
// packet is normal.
const failuresUntilDown = 3

// upstreamHealth logs when a server stops answering and when it answers again. One entry for each failed query would
// fill the log during an outage.
type upstreamHealth struct {
	mu       sync.Mutex
	failures map[UpstreamResolver]int // In a row. Servers that answer are not in it.
}

func (h *upstreamHealth) recordFailure(server UpstreamResolver, err error, logger *slog.Logger) {
	h.mu.Lock()
	h.failures[server]++
	hasGoneDown := h.failures[server] == failuresUntilDown
	h.mu.Unlock()
	if hasGoneDown {
		logger.Warn("upstream does not answer", "server", server.Addr, "error", err)
	}
}

func (h *upstreamHealth) recordAnswer(server UpstreamResolver, logger *slog.Logger) {
	h.mu.Lock()
	wasDown := h.failures[server] >= failuresUntilDown
	delete(h.failures, server)
	h.mu.Unlock()
	if wasDown {
		logger.Info("upstream answers again", "server", server.Addr)
	}
}
