package api

import (
	"context"
	"net/http"

	"github.com/WhiZTiM/minidns/app/api/models"
)

// requestState is what the middleware finds out about one request. There is one for each request, and it is only
// used by the goroutine that answers it.
type requestState struct {
	requestID    string
	cluster      models.ClusterInfo
	response     *responseRecorder
	route        *Route // Nil if the path is unknown.
	headers      Headers
	identity     Identity
	isIdentified bool
	errorCode    models.ErrorCode // Empty if the request succeeded.
}

// routeName is what the log shows. It has no part that the client chose, because IDs and names in a path can be
// private.
func (s *requestState) routeName() string {
	if s.route == nil {
		return "unknown"
	}
	return BasePath + s.route.Path
}

type stateKey struct{}

// stateOf returns an empty state for a request that did not pass through [API.NewHandler].
func stateOf(req *http.Request) *requestState { return stateFrom(req.Context()) }

func stateFrom(ctx context.Context) *requestState {
	if state, ok := ctx.Value(stateKey{}).(*requestState); ok {
		return state
	}
	return &requestState{}
}

func contextWithState(ctx context.Context, state *requestState) context.Context {
	return context.WithValue(ctx, stateKey{}, state)
}

func clusterInfoOf(req *http.Request) models.ClusterInfo { return stateOf(req).cluster }

// RequestID returns the ID of the request, which is also in the X-Request-Id of the response and in the log.
func RequestID(ctx context.Context) string { return stateFrom(ctx).requestID }

// RequestHeaders returns the headers of the request, checked and parsed.
func RequestHeaders(ctx context.Context) Headers { return stateFrom(ctx).headers }

// RequestIdentity returns who sent the request. It reports false on a public route.
func RequestIdentity(ctx context.Context) (Identity, bool) {
	state := stateFrom(ctx)
	return state.identity, state.isIdentified
}
