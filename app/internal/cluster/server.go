package cluster

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/WhiZTiM/minidns/app/internal/logging"
)

// shutdownTimeout is how long messages in progress may take to finish at shutdown.
const shutdownTimeout = 5 * time.Second

// Server accepts the connections of other nodes, and passes their messages to the [PostOffice].
type Server struct {
	postOffice *PostOffice
	members    *Members
	logger     *slog.Logger
	httpServer *http.Server
	listener   net.Listener
}

func newServer(postOffice *PostOffice, members *Members, logger *slog.Logger) *Server {
	s := &Server{
		postOffice: postOffice,
		members:    members,
		logger:     logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST "+messagesPath, s.receiveMessage)
	s.httpServer = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          logging.NewHTTPErrorLog(logger),
	}

	return s
}

func (s *Server) listen(addr string, tlsConfig *tls.Config) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("open cluster listener: %w", err)
	}

	s.listener = tls.NewListener(listener, tlsConfig)
	return nil
}

// serve accepts connections until shutdown is called, and then returns nil.
func (s *Server) serve() error {
	if err := s.httpServer.Serve(s.listener); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("cluster listener stopped: %w", err)
	}

	return nil
}

func (s *Server) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := s.httpServer.Shutdown(ctx); err != nil {
		s.httpServer.Close()
		return fmt.Errorf("shut down cluster listener: %w", err)
	}

	return nil
}

func (s *Server) receiveMessage(w http.ResponseWriter, r *http.Request) {
	sender := certificateName(r.TLS.PeerCertificates[0]) // TLS verified it already.
	if !s.members.IsPeer(sender) {
		s.logger.Debug("message refused", "node", sender, "client", r.RemoteAddr, "error", "not a member")
		http.Error(w, "not a member of this cluster", http.StatusForbidden)
		return
	}

	var envelope MsgEnvelope
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxMessageSize)).Decode(&envelope); err != nil {
		s.logger.Debug("message refused", "node", sender, "error", err)
		http.Error(w, errBadEnvelope.Error(), http.StatusBadRequest)
		return
	}

	reply, err := s.postOffice.receive(r.Context(), sender, envelope)
	if err != nil {
		s.logger.Debug("message refused", "node", sender, "type", envelope.Type, "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if reply == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	encoded, err := json.Marshal(reply)
	if err != nil {
		s.logger.Error("reply not encoded", "type", envelope.Type, "error", err)
		http.Error(w, "reply not encoded", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(encoded)
}
