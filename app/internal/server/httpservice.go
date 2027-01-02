// Package server runs the node's HTTP and HTTPS listeners.
package server

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/WhiZTiM/minidns/app/internal/logging"
)

// shutdownTimeout is how long requests in progress may take to finish at shutdown. It is longer than the 5
// seconds that [http.Server.Shutdown] waits for a connection that has not sent a request, and shorter than the 10
// seconds that Docker waits before it kills a container.
const shutdownTimeout = 8 * time.Second

// HTTPConfig holds the addresses to listen on, as host:port. An empty address is not listened on.
type HTTPConfig struct {
	HTTPAddr  string
	HTTPSAddr string
}

// HTTPService answers HTTP and HTTPS requests. Call [HTTPService.Listen], then [HTTPService.Run].
type HTTPService struct {
	config     HTTPConfig
	logger     *slog.Logger
	httpServer *http.Server
	plain      net.Listener // Nil if not configured.
	secure     net.Listener // Nil if not configured.
}

// HTTPServiceOption configures an [HTTPService].
type HTTPServiceOption func(*HTTPService)

// WithLogger sets where the service logs. By default it does not log.
func WithLogger(logger *slog.Logger) HTTPServiceOption {
	return func(s *HTTPService) { s.logger = logger }
}

// NewHTTPService returns a service that answers requests with handler. It opens no ports.
func NewHTTPService(config HTTPConfig, handler http.Handler, opts ...HTTPServiceOption) *HTTPService {
	s := &HTTPService{
		config: config,
		logger: slog.New(slog.DiscardHandler),
	}
	for _, opt := range opts {
		opt(s)
	}
	s.httpServer = &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          logging.NewHTTPErrorLog(s.logger),
	}
	return s
}

// Listen opens the configured ports. If one cannot be opened, none stays open. Requests are answered once
// [HTTPService.Run] is called.
func (s *HTTPService) Listen() error {
	if s.config.HTTPSAddr != "" {
		cert, err := selfSignedCertificate()
		if err != nil {
			return fmt.Errorf("generate certificate: %w", err)
		}
		s.httpServer.TLSConfig = &tls.Config{
			Certificates: []tls.Certificate{cert},
			MinVersion:   tls.VersionTLS12,
			// Without "h2" here, HTTPS offers HTTP/2 but cannot speak it if the plain listener happens to start first.
			NextProtos: []string{"h2", "http/1.1"},
		}
		s.secure, err = net.Listen("tcp", s.config.HTTPSAddr)
		if err != nil {
			return fmt.Errorf("open HTTPS listener: %w", err)
		}
	}

	if s.config.HTTPAddr != "" {
		var err error
		s.plain, err = net.Listen("tcp", s.config.HTTPAddr)
		if err != nil {
			if s.secure != nil {
				s.secure.Close()
			}
			return fmt.Errorf("open HTTP listener: %w", err)
		}
	}
	return nil
}

// Run answers requests until ctx is done or a listener fails, then stops every listener. It returns nil after a
// clean shutdown.
func (s *HTTPService) Run(ctx context.Context) error {
	stopped := make(chan error, 2)
	running := 0
	if s.plain != nil {
		running++
		go func() { stopped <- s.httpServer.Serve(s.plain) }()
		s.logger.Info("listening", "protocol", "http", "address", s.plain.Addr().String())
	}
	if s.secure != nil {
		running++
		go func() { stopped <- s.httpServer.ServeTLS(s.secure, "", "") }()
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
	if shutdownErr := s.httpServer.Shutdown(shutdownCtx); shutdownErr != nil {
		s.httpServer.Close()
		err = errors.Join(err, fmt.Errorf("shut down: %w", shutdownErr))
	}
	for range running {
		if stopErr := <-stopped; !errors.Is(stopErr, http.ErrServerClosed) {
			err = errors.Join(err, stopErr)
		}
	}
	return err
}
