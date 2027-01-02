package server

import (
	"bytes"
	"context"
	"crypto/tls"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

func answerWithPath(w http.ResponseWriter, r *http.Request) {
	io.WriteString(w, r.Method+" "+r.URL.Path)
}

// start serves on loopback ports until the returned stop is called, which reports what Run returned.
func start(t *testing.T, config HTTPConfig) (s *HTTPService, stop func() error) {
	t.Helper()
	s = NewHTTPService(config, http.HandlerFunc(answerWithPath))
	if err := s.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- s.Run(ctx) }()
	return s, func() error {
		cancel()
		return wait(t, served)
	}
}

func wait(t *testing.T, served <-chan error) error {
	t.Helper()
	select {
	case err := <-served:
		return err
	case <-time.After(shutdownTimeout + 5*time.Second):
		t.Fatal("the server did not stop")
		return nil
	}
}

func newClient(t *testing.T) *http.Client {
	transport := &http.Transport{
		TLSClientConfig:   &tls.Config{InsecureSkipVerify: true}, // The certificate is generated at start.
		ForceAttemptHTTP2: true,                                  // As browsers do. A custom TLSClientConfig disables it.
	}
	t.Cleanup(transport.CloseIdleConnections)
	return &http.Client{
		Transport: transport,
		Timeout:   5 * time.Second,
	}
}

func checkClosed(t *testing.T, addr string) {
	t.Helper()
	if conn, err := net.DialTimeout("tcp", addr, time.Second); err == nil {
		conn.Close()
		t.Errorf("%s still accepts connections", addr)
	}
}

func TestHTTPService(t *testing.T) {
	s, stop := start(t, HTTPConfig{
		HTTPAddr:  "127.0.0.1:0",
		HTTPSAddr: "127.0.0.1:0",
	})
	plain, secure := s.plain.Addr().String(), s.secure.Addr().String()
	client := newClient(t)

	for _, tt := range []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/some/path", http.StatusOK, "GET /some/path"},
		{"POST", "/", http.StatusOK, "POST /"},
	} {
		for _, base := range []string{"http://" + plain, "https://" + secure} {
			t.Run(tt.method+" "+base+tt.path, func(t *testing.T) {
				req, err := http.NewRequest(tt.method, base+tt.path, nil)
				if err != nil {
					t.Fatal(err)
				}
				resp, err := client.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				body, err := io.ReadAll(resp.Body)
				if err != nil {
					t.Fatal(err)
				}
				if resp.StatusCode != tt.status || string(body) != tt.body {
					t.Errorf("got %d %q, want %d %q", resp.StatusCode, body, tt.status, tt.body)
				}
			})
		}
	}

	if err := stop(); err != nil {
		t.Errorf("Run returned %v after a shutdown", err)
	}
	checkClosed(t, plain)
	checkClosed(t, secure)
}

// The order in which the two listeners start must not matter. It differs between runs, so this starts many servers.
func TestHTTPServiceHTTP2WithBothListeners(t *testing.T) {
	for range 100 {
		s, stop := start(t, HTTPConfig{
			HTTPAddr:  "127.0.0.1:0",
			HTTPSAddr: "127.0.0.1:0",
		})
		resp, err := newClient(t).Get("https://" + s.secure.Addr().String() + "/healthz")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.ProtoMajor != 2 {
			t.Fatalf("got %s, want HTTP/2", resp.Proto)
		}
		if err := stop(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHTTPServiceFinishesRequestsAtShutdown(t *testing.T) {
	s := NewHTTPService(
		HTTPConfig{HTTPAddr: "127.0.0.1:0"},
		http.HandlerFunc(answerWithPath),
	)
	if err := s.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	shutdown := make(chan struct{})
	s.httpServer.RegisterOnShutdown(func() { close(shutdown) })
	s.httpServer.Handler = http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		cancel()
		<-shutdown
	})
	served := make(chan error, 1)
	go func() { served <- s.Run(ctx) }()

	resp, err := newClient(t).Get("http://" + s.plain.Addr().String())
	if err != nil {
		t.Error(err)
	} else {
		resp.Body.Close()
	}
	if err := wait(t, served); err != nil {
		t.Error(err)
	}
}

func TestHTTPServiceRefusesOldTLS(t *testing.T) {
	s, stop := start(t, HTTPConfig{HTTPSAddr: "127.0.0.1:0"})
	conn, err := tls.Dial("tcp", s.secure.Addr().String(), &tls.Config{
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS10,
		MaxVersion:         tls.VersionTLS11,
	})
	if err == nil {
		conn.Close()
		t.Error("TLS 1.1 was accepted")
	}
	if err := stop(); err != nil {
		t.Error(err)
	}
}

func TestHTTPServiceStopsWhenOneListenerFails(t *testing.T) {
	s := NewHTTPService(
		HTTPConfig{
			HTTPAddr:  "127.0.0.1:0",
			HTTPSAddr: "127.0.0.1:0",
		},
		http.HandlerFunc(answerWithPath),
	)
	if err := s.Listen(); err != nil {
		t.Fatal(err)
	}
	s.plain.Close()

	served := make(chan error, 1)
	go func() { served <- s.Run(t.Context()) }()
	if err := wait(t, served); err == nil {
		t.Error("expected an error")
	}
	checkClosed(t, s.secure.Addr().String())
}

func TestHTTPServiceAddressInUse(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	// A port that was free a moment ago, to see that it is not left open.
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	free.Close()

	for name, config := range map[string]HTTPConfig{
		"http":  {HTTPAddr: busy.Addr().String(), HTTPSAddr: free.Addr().String()},
		"https": {HTTPAddr: free.Addr().String(), HTTPSAddr: busy.Addr().String()},
	} {
		t.Run(name, func(t *testing.T) {
			if err := NewHTTPService(config, http.HandlerFunc(answerWithPath)).Listen(); err == nil {
				t.Error("expected an error")
			}
			checkClosed(t, free.Addr().String())
		})
	}
}

func TestHTTPServiceLogsFailedHandshakesOnlyForDebugging(t *testing.T) {
	var logged bytes.Buffer // Read after the server has stopped.
	s := NewHTTPService(
		HTTPConfig{HTTPSAddr: "127.0.0.1:0"},
		http.HandlerFunc(answerWithPath),
		WithLogger(slog.New(slog.NewTextHandler(&logged, &slog.HandlerOptions{Level: slog.LevelDebug}))),
	)
	if err := s.Listen(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() { served <- s.Run(ctx) }()

	if conn, err := tls.Dial("tcp", s.secure.Addr().String(), nil); err == nil {
		conn.Close()
		t.Error("the generated certificate was trusted")
	}
	cancel()
	if err := wait(t, served); err != nil {
		t.Error(err)
	}
	if !strings.Contains(logged.String(), `level=DEBUG msg="http: TLS handshake error`) {
		t.Errorf("log = %s", &logged)
	}
}
