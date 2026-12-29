package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/VictoriaMetrics/metrics"
)

func TestRouter(t *testing.T) {
	const (
		text = "text/plain; charset=utf-8"
		api  = "application/json"
	)
	metricsSet := metrics.NewSet()
	metricsSet.NewCounter("minidns_test_total").Inc()
	r := NewRouter(metricsSet)

	for _, tt := range []struct {
		method, path string
		status       int
		contentType  string
		body         string // Part of it.
	}{
		{"GET", "/healthz", http.StatusOK, text, "healthy\n"},
		{"POST", "/healthz", http.StatusNotFound, text, "404 page not found"},
		{"GET", "/metrics", http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", "minidns_test_total 1\n"},
		{"GET", "/metrics", http.StatusOK, "text/plain; version=0.0.4; charset=utf-8", "go_goroutines "},
		{"GET", "/api/", http.StatusNotFound, api, "not_found"},
		{"GET", "/api/v1/unknown", http.StatusNotFound, api, "not_found"},
		{"POST", "/api/v1/unknown", http.StatusNotFound, api, "not_found"},
		{"GET", "/", http.StatusOK, text, "web UI"},
		{"GET", "/dns/zones", http.StatusOK, text, "web UI"},
		{"GET", "/apiary", http.StatusOK, text, "web UI"},
		{"POST", "/dns/zones", http.StatusNotFound, text, "404 page not found"},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			r.ServeHTTP(recorder, httptest.NewRequest(tt.method, tt.path, nil))
			if recorder.Code != tt.status {
				t.Errorf("status = %d, want %d", recorder.Code, tt.status)
			}
			if got := recorder.Header().Get("Content-Type"); got != tt.contentType {
				t.Errorf("content type = %q, want %q", got, tt.contentType)
			}
			if !strings.Contains(recorder.Body.String(), tt.body) {
				t.Errorf("no %q in %q", tt.body, recorder.Body.String())
			}
			if tt.contentType == api && !json.Valid(recorder.Body.Bytes()) {
				t.Errorf("invalid JSON: %s", recorder.Body.String())
			}
		})
	}
}
