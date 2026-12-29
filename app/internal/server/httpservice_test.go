package server

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/VictoriaMetrics/metrics"
)

// start serves on loopback ports until the returned stop is called, which reports what Run returned.
func start(t *testing.T, config HTTPConfig) (s *HTTPService, stop func() error) {
	t.Helper()
	s = NewHTTPService(config)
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
		{"GET", "/healthz", http.StatusOK, "healthy\n"},
		{"POST", "/healthz", http.StatusNotFound, "404 page not found\n"},
		{"GET", "/", http.StatusNotFound, "404 page not found\n"},
		{"GET", "/healthz/more", http.StatusNotFound, "404 page not found\n"},
		{"GET", "/api/v1/health", http.StatusNotFound, "404 page not found\n"},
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
	s := NewHTTPService(HTTPConfig{HTTPAddr: "127.0.0.1:0"})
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
	s := NewHTTPService(HTTPConfig{
		HTTPAddr:  "127.0.0.1:0",
		HTTPSAddr: "127.0.0.1:0",
	})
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
			if err := NewHTTPService(config).Listen(); err == nil {
				t.Error("expected an error")
			}
			checkClosed(t, free.Addr().String())
		})
	}
}

func TestHTTPServiceMetrics(t *testing.T) {
	set := metrics.NewSet()
	set.NewCounter("minidns_test_total").Inc()
	for name, tt := range map[string]struct {
		opts   []HTTPServiceOption
		status int
		want   []string
	}{
		"with metrics":    {[]HTTPServiceOption{WithMetrics(set)}, http.StatusOK, []string{"minidns_test_total 1\n", "go_goroutines "}},
		"without metrics": {nil, http.StatusNotFound, nil},
	} {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler := NewHTTPService(HTTPConfig{}, tt.opts...).httpServer.Handler
			handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/metrics", nil))
			if recorder.Code != tt.status {
				t.Errorf("status = %d, want %d", recorder.Code, tt.status)
			}
			for _, want := range tt.want {
				if !strings.Contains(recorder.Body.String(), want) {
					t.Errorf("no %q in the output", want)
				}
			}
		})
	}
}
