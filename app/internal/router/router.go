// Package router decides what answers each HTTP request.
package router

import (
	"io"
	"net/http"

	"github.com/VictoriaMetrics/metrics"
)

// Router sends API paths to the API, and paths that nothing else answers to the web UI.
type Router struct {
	mux     *http.ServeMux
	metrics *metrics.Set
}

// NewRouter returns a router that serves metricsSet, and the metrics of the process, at /metrics.
func NewRouter(metricsSet *metrics.Set) *Router {
	r := &Router{
		mux:     http.NewServeMux(),
		metrics: metricsSet,
	}
	r.mux.HandleFunc("GET /healthz", r.serveHealth)
	r.mux.HandleFunc("GET /metrics", r.serveMetrics)
	r.mux.HandleFunc("/api/", r.serveUnknownAPIPath)
	r.mux.HandleFunc("/", r.serveUI)
	return r
}

// ServeHTTP implements [http.Handler].
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

// serveHealth always reports healthy. There are no health checks yet, so a node that answers is healthy.
func (r *Router) serveHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "healthy\n")
}

// serveMetrics writes the Prometheus text format.
func (r *Router) serveMetrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	r.metrics.WritePrometheus(w)
	metrics.WriteProcessMetrics(w)
}

// serveUnknownAPIPath answers in JSON, so that an API client never gets a page of the web UI.
func (r *Router) serveUnknownAPIPath(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	io.WriteString(w, `{"error":{"code":"not_found","message":"There is no such API path.","retryable":false}}`+"\n")
}

// serveUI is a placeholder until there is a web UI. It answers every path, because the UI will have pages at
// paths that only the browser knows.
func (r *Router) serveUI(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet && req.Method != http.MethodHead {
		http.NotFound(w, req)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, "minidns is running. The web UI does not exist yet.\n")
}
