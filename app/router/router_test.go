package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/VictoriaMetrics/metrics"

	"github.com/WhiZTiM/minidns/app/api"
)

type anyHost struct{}

func (anyHost) IsOwnHost(string) bool { return true }

func TestRouter(t *testing.T) {
	const (
		text     = "text/plain; charset=utf-8"
		jsonType = "application/json"
	)
	metricsSet := metrics.NewSet()
	metricsSet.NewCounter("minidns_test_total").Inc()
	nodeAPI, err := api.NewAPI("node-a", api.WithHosts(anyHost{}))
	if err != nil {
		t.Fatal(err)
	}
	r := NewRouter(metricsSet, nodeAPI)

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
		{"GET", "/api/v1/openapi.json", http.StatusOK, jsonType, `"openapi"`},
		{"POST", "/api/v1/openapi.json", http.StatusMethodNotAllowed, jsonType, "method_not_allowed"},
		{"GET", "/api/", http.StatusNotFound, jsonType, `{"c":{"p":"node-a","s":"node-a"},"error":{"code":"not_found",`},
		{"GET", "/api/v1/unknown", http.StatusNotFound, jsonType, "not_found"},
		{"POST", "/api/v1/unknown", http.StatusNotFound, jsonType, "not_found"},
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
			if tt.contentType == jsonType && !json.Valid(recorder.Body.Bytes()) {
				t.Errorf("invalid JSON: %s", recorder.Body.String())
			}
		})
	}
}
