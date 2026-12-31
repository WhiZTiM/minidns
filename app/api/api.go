// Package api answers the HTTP API under /api/v1, as RFC 0008 describes it. It has what every endpoint shares: the
// envelope, errors, the checks of headers, signing in and roles. docs/dev-doc/API_ENDPOINTS.md says how to add one.
package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"

	"github.com/WhiZTiM/minidns/app/api/models"
)

// DefaultMaxBodySize is the usual limit for the body of a request. With it, a request that goes to another node fits
// in one frame of the cluster link.
const DefaultMaxBodySize = 512 << 10

// API holds what the endpoints share. [API.NewHandler] makes a handler from them.
type API struct {
	nodeName      string
	logger        *slog.Logger
	maxBodySize   int64
	hosts         HostChecker
	nodes         Nodes
	authenticator Authenticator
	csrfVerifier  CSRFVerifier
	idempotency   IdempotencyStore
	crossOrigin   *http.CrossOriginProtection
}

// APIOption configures an [API].
type APIOption func(*API)

// WithLogger sets where the API logs. By default it does not log.
func WithLogger(logger *slog.Logger) APIOption {
	return func(a *API) { a.logger = logger }
}

// WithMaxBodySize replaces [DefaultMaxBodySize], in bytes. A [Route] can have its own limit.
func WithMaxBodySize(limit int64) APIOption {
	return func(a *API) { a.maxBodySize = limit }
}

// WithHosts sets which Host headers are accepted. By default they are those of [NewSystemAllowedHosts].
func WithHosts(hosts HostChecker) APIOption {
	return func(a *API) { a.hosts = hosts }
}

// WithNodes connects the API to the cluster. By default the node is alone, and its own primary.
func WithNodes(nodes Nodes) APIOption {
	return func(a *API) { a.nodes = nodes }
}

// WithAuthenticator sets how requests are signed in. By default nobody is, and only public routes answer.
func WithAuthenticator(authenticator Authenticator) APIOption {
	return func(a *API) { a.authenticator = authenticator }
}

// WithCSRFVerifier sets how X-CSRF-Token is checked. By default every token is refused.
func WithCSRFVerifier(verifier CSRFVerifier) APIOption {
	return func(a *API) { a.csrfVerifier = verifier }
}

// WithIdempotencyStore sets where an Idempotency-Key is looked up. By default none is known, and A RETRY IS APPLIED
// TWICE.
func WithIdempotencyStore(store IdempotencyStore) APIOption {
	return func(a *API) { a.idempotency = store }
}

// NewAPI returns the API of the node with this name. It fails if [IsNodeName] does not accept the name.
func NewAPI(nodeName string, opts ...APIOption) (*API, error) {
	if !IsNodeName(nodeName) {
		return nil, fmt.Errorf("node name %q must have 1 to %d letters, digits or characters of \"-._\", "+
			"with a letter or digit at both ends, and not be %q or %q", nodeName, maxNodeNameLength, hostPrimary, hostSelf)
	}
	a := &API{
		nodeName:      nodeName,
		logger:        slog.New(slog.DiscardHandler),
		maxBodySize:   DefaultMaxBodySize,
		nodes:         singleNode(nodeName),
		authenticator: refusingAuthenticator{},
		csrfVerifier:  refusingCSRFVerifier{},
		idempotency:   forgetfulIdempotencyStore{},
		crossOrigin:   http.NewCrossOriginProtection(),
	}
	for _, opt := range opts {
		opt(a)
	}
	if a.maxBodySize <= 0 {
		return nil, errors.New("the size limit for bodies must be positive")
	}
	if a.hosts == nil {
		hosts, err := NewSystemAllowedHosts()
		if err != nil {
			return nil, err
		}
		a.hosts = hosts
	}
	return a, nil
}

// NewHandler returns a handler that answers every path under /api/: the routes, and an error for everything else. As
// [http.ServeMux] does, it panics if there is a mistake in the routes.
func (a *API) NewHandler(routes []Route) http.Handler {
	mux := http.NewServeMux()
	for _, route := range routes {
		if err := route.check(); err != nil {
			panic(fmt.Sprintf("api: route %s: %v", route.Pattern(), err))
		}
		handler := chain(a.answer(route.Handler), a.routeSteps(&route)...)
		mux.HandleFunc(route.Pattern(), func(w http.ResponseWriter, req *http.Request) {
			stateOf(req).route = &route
			handler.ServeHTTP(w, req)
		})
	}
	mux.HandleFunc(unknownPattern, func(w http.ResponseWriter, req *http.Request) {
		a.answerUnknown(mux, w, req)
	})
	return chain(mux, a.commonSteps()...)
}

// answer is where the errors of all handlers arrive.
func (a *API) answer(handler Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		err := handler(w, req)
		if err == nil && !stateOf(req).response.hasStarted() {
			err = errors.New("the handler returned without an answer")
		}
		if err != nil {
			a.writeError(w, req, err)
		}
	})
}

// unknownPattern matches what no route does.
const unknownPattern = "/"

var allMethods = append([]string{http.MethodHead, http.MethodOptions, http.MethodConnect, http.MethodTrace}, routeMethods...)

// answerUnknown answers a path without a route, or a route without this method. ServeMux would answer the second in
// plain text, and a pattern without a method for each path could conflict with another route.
func (a *API) answerUnknown(mux *http.ServeMux, w http.ResponseWriter, req *http.Request) {
	var allowed []string
	probe := req.WithContext(req.Context()) // A copy.
	for _, method := range allMethods {
		probe.Method = method
		if _, pattern := mux.Handler(probe); pattern != unknownPattern {
			allowed = append(allowed, method)
		}
	}
	if len(allowed) == 0 {
		a.writeError(w, req, NewNotFoundError("There is no such API path."))
		return
	}
	slices.Sort(allowed)
	list := strings.Join(allowed, ", ")
	w.Header().Set("Allow", list)
	a.writeError(w, req, NewError(models.CodeMethodNotAllowed, "This path only answers %s.", list))
}
