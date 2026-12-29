// Package server serves the node's HTTP and HTTPS endpoints.
package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// shutdownTimeout is how long requests in progress may take to finish at shutdown. It is longer than the 5
// seconds that [http.Server.Shutdown] waits for a connection that has not sent a request, and shorter than the 10
// seconds that Docker waits before it kills a container.
const shutdownTimeout = 8 * time.Second

// Config holds the addresses to listen on, as host:port. An empty address is not listened on.
type Config struct {
	HTTPAddr  string
	HTTPSAddr string
}

// Server is one HTTP server with a plain listener, a TLS listener or both.
type Server struct {
	logger *slog.Logger
	http   *http.Server
	plain  net.Listener // Nil if not configured.
	secure net.Listener // Nil if not configured.
}

// Listen opens the configured listeners. If one cannot be opened, none stays open. Requests are answered once
// [Server.Serve] runs.
func Listen(logger *slog.Logger, config Config) (*Server, error) {
	s := &Server{
		logger: logger,
		http: &http.Server{
			Handler:           newHandler(),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       time.Minute,
			MaxHeaderBytes:    16 << 10,
			ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
		},
	}

	if config.HTTPSAddr != "" {
		cert, err := selfSignedCertificate()
		if err != nil {
			return nil, fmt.Errorf("generate certificate: %w", err)
		}
		s.http.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
			// Without "h2" here, HTTPS offers HTTP/2 but cannot speak it if the plain listener happens to start first.
			NextProtos: []string{"h2", "http/1.1"},
		}
		s.secure, err = net.Listen("tcp", config.HTTPSAddr)
		if err != nil {
			return nil, fmt.Errorf("open HTTPS listener: %w", err)
		}
	}

	if config.HTTPAddr != "" {
		var err error
		s.plain, err = net.Listen("tcp", config.HTTPAddr)
		if err != nil {
			if s.secure != nil {
				s.secure.Close()
			}
			return nil, fmt.Errorf("open HTTP listener: %w", err)
		}
	}
	return s, nil
}

// Serve answers requests until ctx is done or a listener fails, then stops every listener. It returns nil after a
// clean shutdown.
func (s *Server) Serve(ctx context.Context) error {
	stopped := make(chan error, 2)
	running := 0
	if s.plain != nil {
		running++
		go func() { stopped <- s.http.Serve(s.plain) }()
		s.logger.Info("listening", "protocol", "http", "address", s.plain.Addr().String())
	}
	if s.secure != nil {
		running++
		go func() { stopped <- s.http.ServeTLS(s.secure, "", "") }()
		s.logger.Info("listening", "protocol", "https", "address", s.secure.Addr().String())
		s.logger.Warn("HTTPS uses a self-signed certificate generated at start, which clients do not trust")
	}

	var err error
	select {
	case <-ctx.Done():
		s.logger.Info("shutting down")
	case err = <-stopped:
		running--
	}

	// ctx may be done already, and the shutdown needs time of its own.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if shutdownErr := s.http.Shutdown(shutdownCtx); shutdownErr != nil {
		s.http.Close()
		err = errors.Join(err, fmt.Errorf("shut down: %w", shutdownErr))
	}
	for range running {
		if stopErr := <-stopped; !errors.Is(stopErr, http.ErrServerClosed) {
			err = errors.Join(err, stopErr)
		}
	}
	return err
}

func newHandler() http.Handler {
	mux := http.NewServeMux()
	// There are no health checks yet, so a node that answers is healthy.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, "healthy\n")
	})
	// Without this, other methods on /healthz would get 405.
	mux.Handle("/", http.NotFoundHandler())
	return mux
}
