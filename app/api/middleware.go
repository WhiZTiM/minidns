package api

import (
	"crypto/rand"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"slices"
	"time"

	"github.com/WhiZTiM/minidns/app/api/models"
)

// middleware wraps a handler with one step that every request takes.
type middleware func(http.Handler) http.Handler

// chain puts the steps around handler. The first one sees the request first.
func chain(handler http.Handler, steps ...middleware) http.Handler {
	for _, step := range slices.Backward(steps) {
		handler = step(handler)
	}
	return handler
}

// commonSteps are for every path under /api/, also for those that do not exist.
//
//  1. The request ID comes first, so that every answer and every line of the log has it.
//  2. The log is outside the recovery, so that it sees the status that a panic leads to.
//  3. The recovery is outside everything that could panic.
//  4. Host and Origin come before anything that depends on the request, so that a foreign web page learns nothing.
func (a *API) commonSteps() []middleware {
	return []middleware{
		a.beginRequest,
		a.logRequest,
		a.recoverPanic,
		a.checkHostAndOrigin,
	}
}

// routeSteps come after the route is known.
//
//  1. The size of the body is limited before anything could read it.
//  2. The headers are checked before a step uses them.
//  3. The node is chosen before signing in, because the node that answers checks the session or token itself.
//  4. Signing in, 5. the role and 6. the CSRF token each need the one before.
//  7. The Idempotency-Key comes last, so that only somebody who may make a change learns that it was made.
func (a *API) routeSteps(route *Route) []middleware {
	return []middleware{
		a.limitBody(route),
		a.checkHeaders(route),
		a.routeToNode(route),
		a.authenticate(route),
		a.authorise(route),
		a.checkCSRFToken(route),
		a.recogniseRetry(route),
	}
}

// beginRequest gives the request its state and its ID. An ID that a client sends is ignored: it could be used to
// confuse the log, and nothing needs it.
func (a *API) beginRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		state := &requestState{
			requestID: rand.Text(),
			cluster:   models.ClusterInfo{ProcessedBy: a.nodeName, Self: a.nodeName},
			response:  &responseRecorder{ResponseWriter: w},
		}
		w.Header().Set(headerRequestID, state.requestID)
		next.ServeHTTP(state.response, req.WithContext(contextWithState(req.Context(), state)))
	})
}

// logRequest writes one line for each request. It leaves out what can be private or secret: the path as it was sent,
// the query, all headers and the body.
func (a *API) logRequest(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		isAborted := true
		defer func() {
			state := stateOf(req)
			method := req.Method
			if !slices.Contains(allMethods, method) {
				method = "other" // The client can choose any text.
			}
			attrs := []any{
				"request_id", state.requestID,
				"method", method,
				"route", state.routeName(),
				"status", state.response.status,
				"bytes", state.response.bytes,
				"duration", time.Since(start),
			}
			if state.errorCode != "" {
				attrs = append(attrs, "code", string(state.errorCode))
			}
			if isAborted {
				attrs = append(attrs, "aborted", true)
			}
			a.logger.Log(req.Context(), requestLogLevel(state, isAborted), "API request", attrs...)
		}()
		next.ServeHTTP(w, req)
		isAborted = false
	})
}

// requestLogLevel leaves reads that worked and requests that were refused to debugging. The UI asks every few seconds,
// also after its session has ended.
func requestLogLevel(state *requestState, isAborted bool) slog.Level {
	status := state.response.status
	isRead := state.route != nil && !state.route.IsWrite
	isRefused := status >= 400 && status < 500
	if !isAborted && (isRefused || isRead && status < 500) {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

// panicError is what a handler panicked with.
type panicError struct {
	cause any
	stack []byte
}

func (e *panicError) Error() string { return fmt.Sprintf("panic: %v", e.cause) }

// recoverPanic answers with an error when a handler panics. The server goes on.
func (a *API) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		defer func() {
			cause := recover()
			if cause == nil {
				return
			}
			if cause == http.ErrAbortHandler {
				panic(cause) // Meant for net/http, which closes the connection without a word.
			}
			a.writeError(w, req, &panicError{cause: cause, stack: debug.Stack()})
		}()
		next.ServeHTTP(w, req)
	})
}

func (a *API) checkHostAndOrigin(next http.Handler) http.Handler {
	return a.step(next, func(_ http.ResponseWriter, req *http.Request) error {
		if host, ok := splitHostHeader(req.Host); !ok || !a.hosts.IsOwnHost(host) {
			return NewError(models.CodeForbidden, "The Host header is not a name or address of this server. "+
				"If it is right, add it with --http-allowed-host.")
		}
		// It compares Sec-Fetch-Site, or Origin and Host if the browser does not send that, and lets reads through.
		if err := a.crossOrigin.Check(req); err != nil {
			return NewError(models.CodeForbidden, "This request comes from another website, which may not change anything here.")
		}
		return nil
	})
}

func (a *API) limitBody(route *Route) middleware {
	limit := route.MaxBodySize
	if limit == 0 {
		limit = a.maxBodySize
	}
	return func(next http.Handler) http.Handler {
		return a.step(next, func(_ http.ResponseWriter, req *http.Request) error {
			if req.ContentLength > limit {
				return newTooLargeError(limit)
			}
			// It gets the writer of net/http, which then closes the connection if the limit is passed.
			req.Body = http.MaxBytesReader(stateOf(req).response.ResponseWriter, req.Body, limit)
			return nil
		})
	}
}

func (a *API) checkHeaders(route *Route) middleware {
	return func(next http.Handler) http.Handler {
		return a.step(next, func(_ http.ResponseWriter, req *http.Request) (err error) {
			stateOf(req).headers, err = parseHeaders(req.Header, route)
			return err
		})
	}
}

// routeToNode answers with an error if another node should serve the request. Requests are not passed on yet.
func (a *API) routeToNode(route *Route) middleware {
	return func(next http.Handler) http.Handler {
		return a.step(next, func(_ http.ResponseWriter, req *http.Request) error {
			node, err := a.chooseNode(route, stateOf(req).headers.Host)
			if err != nil {
				return err
			}
			if node != a.nodeName {
				// STUB: the relay over the cluster link will replace this.
				return NewError(models.CodeNodeUnreachable, "Node %s has to answer this, and %s cannot pass requests on yet.", node, a.nodeName)
			}
			return nil
		})
	}
}

func (a *API) authenticate(route *Route) middleware {
	return func(next http.Handler) http.Handler {
		return a.step(next, func(_ http.ResponseWriter, req *http.Request) error {
			if route.IsPublic {
				return nil
			}
			identity, err := a.authenticator.Authenticate(req)
			if err != nil {
				return err
			}
			if identity.User == "" || !identity.Role.isValid() {
				return fmt.Errorf("the authenticator returned an incomplete identity")
			}
			state := stateOf(req)
			state.identity, state.isIdentified = identity, true
			return nil
		})
	}
}

func (a *API) authorise(route *Route) middleware {
	return func(next http.Handler) http.Handler {
		return a.step(next, func(_ http.ResponseWriter, req *http.Request) error {
			if route.IsPublic || stateOf(req).identity.Role.Includes(route.Role) {
				return nil
			}
			return NewError(models.CodeForbidden, "This needs the role %s.", route.Role)
		})
	}
}

func (a *API) checkCSRFToken(route *Route) middleware {
	return func(next http.Handler) http.Handler {
		return a.step(next, func(_ http.ResponseWriter, req *http.Request) error {
			state := stateOf(req)
			if !route.IsWrite || !state.identity.HasSession {
				return nil
			}
			if state.headers.CSRFToken == "" {
				return NewError(models.CodeForbidden, "X-CSRF-Token is missing. A change made with a session cookie needs it.")
			}
			return a.csrfVerifier.VerifyCSRFToken(req, state.identity, state.headers.CSRFToken)
		})
	}
}

// recogniseRetry answers a write that was made before with the changeset of the first time.
func (a *API) recogniseRetry(route *Route) middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			state := stateOf(req)
			if !route.IsWrite || state.headers.IdempotencyKey == "" {
				next.ServeHTTP(w, req)
				return
			}
			changeset, isKnown, err := a.idempotency.FindChangeset(req.Context(), state.identity.User, state.headers.IdempotencyKey)
			switch {
			case err != nil:
				a.writeError(w, req, fmt.Errorf("look for the idempotency key: %w", err))
			case isKnown:
				// PROPOSED: RFC 0008 does not say what a retry gets. The data of the first answer is not kept.
				if err := WriteChange(w, req, struct{}{}, changeset); err != nil {
					a.writeError(w, req, err)
				}
			default:
				next.ServeHTTP(w, req)
			}
		})
	}
}

// step makes a handler that goes on to next unless check returns an error.
func (a *API) step(next http.Handler, check Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if err := check(w, req); err != nil {
			a.writeError(w, req, err)
			return
		}
		next.ServeHTTP(w, req)
	})
}
