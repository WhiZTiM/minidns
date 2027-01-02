package api

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"github.com/WhiZTiM/minidns/app/api/models"
)

func TestRequestID(t *testing.T) {
	var inContext string
	handler := newTestAPI(t).NewHandler([]Route{{
		Method: "GET", Path: "/a", IsPublic: true,
		Handler: func(w http.ResponseWriter, req *http.Request) error {
			inContext = RequestID(req.Context())
			return WriteData(w, req, "ok")
		},
	}})
	seen := map[string]bool{}
	for range 3 {
		got := send(handler, newTestRequest("GET", "/a", "", "X-Request-Id: chosen-by-client")).Header().Get("X-Request-Id")
		if len(got) < 16 || got != inContext || seen[got] || got == "chosen-by-client" {
			t.Errorf("request ID = %q, in the context %q", got, inContext)
		}
		seen[got] = true
	}
}

func TestLogHasNothingPrivate(t *testing.T) {
	var log bytes.Buffer
	everything := &slog.HandlerOptions{Level: slog.LevelDebug}
	a := newTestAPI(t, asUser(RoleRoot), WithLogger(slog.New(slog.NewTextHandler(&log, everything))))
	handler := a.NewHandler([]Route{{Method: "POST", Path: "/zones/{zone}", Handler: answerOK, Role: RoleEditor, IsWrite: true}})
	recorder := send(handler, newTestRequest("POST", "/zones/private-1?token=private-2", "private-3",
		"Authorization: Bearer private-4", "Cookie: session=private-5", "X-CSRF-Token: private-6", "Idempotency-Key: private-7"))
	send(handler, newTestRequest("PRIVATE-8", "/private-9", ""))

	got := log.String()
	if strings.Contains(strings.ToLower(got), "private") {
		t.Errorf("the log has something private: %s", got)
	}
	for _, want := range []string{
		"request_id=" + recorder.Header().Get("X-Request-Id"), "method=POST", "route=/api/v1/zones/{zone}", "status=200", "bytes=", "duration=",
		"method=other route=unknown status=404", "code=not_found",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
}

func TestRequestLogLevel(t *testing.T) {
	answerWith := func(status int) Handler {
		return func(w http.ResponseWriter, _ *http.Request) error {
			w.WriteHeader(status)
			return nil
		}
	}
	abort := func(http.ResponseWriter, *http.Request) error { panic(http.ErrAbortHandler) }
	for name, tt := range map[string]struct {
		handler Handler
		isWrite bool
		want    string
	}{
		"read":          {answerWith(200), false, "DEBUG"},
		"refused read":  {answerWith(403), false, "DEBUG"},
		"failed read":   {answerWith(503), false, "INFO"},
		"aborted read":  {abort, false, "INFO"},
		"write":         {answerWith(200), true, "INFO"},
		"refused write": {answerWith(409), true, "DEBUG"},
		"failed write":  {answerWith(503), true, "INFO"},
	} {
		t.Run(name, func(t *testing.T) {
			var log bytes.Buffer
			everything := &slog.HandlerOptions{Level: slog.LevelDebug}
			a := newTestAPI(t, asUser(RoleRoot), WithLogger(slog.New(slog.NewTextHandler(&log, everything))))
			handler := a.NewHandler([]Route{{
				Method: "POST", Path: "/a", Handler: tt.handler, Role: RoleEditor, IsWrite: tt.isWrite,
			}})
			func() {
				defer func() { _ = recover() }() // An aborted request panics all the way, as net/http expects.
				send(handler, newTestRequest("POST", "/a", ""))
			}()
			if !strings.Contains(log.String(), "level="+tt.want+` msg="API request"`) {
				t.Errorf("not logged as %s: %s", tt.want, &log)
			}
		})
	}
}

func TestPanicIsLoggedWithItsStack(t *testing.T) {
	var log bytes.Buffer
	handler := newTestAPI(t, WithLogger(slog.New(slog.NewTextHandler(&log, nil)))).NewHandler([]Route{{
		Method: "GET", Path: "/a", IsPublic: true,
		Handler: func(http.ResponseWriter, *http.Request) error { panic("broken") },
	}})
	send(handler, newTestRequest("GET", "/a", ""))
	for _, want := range []string{`error="panic: broken"`, "middleware_test.go", "status=500"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("no %q in %s", want, &log)
		}
	}
}

func TestClientThatLeftIsNotAFault(t *testing.T) {
	var log bytes.Buffer
	handler := newTestAPI(t, WithLogger(slog.New(slog.NewTextHandler(&log, nil)))).NewHandler([]Route{{
		Method: "GET", Path: "/a", IsPublic: true,
		Handler: func(_ http.ResponseWriter, req *http.Request) error { return req.Context().Err() },
	}})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	send(handler, newTestRequest("GET", "/a", "").WithContext(ctx))
	if strings.Contains(log.String(), "ERROR") {
		t.Errorf("log = %s", &log)
	}
}

func TestAuthentication(t *testing.T) {
	routes := []Route{
		{Method: "GET", Path: "/public", Handler: answerOK, IsPublic: true},
		{Method: "GET", Path: "/editor", Handler: answerOK, Role: RoleEditor},
	}
	for name, tt := range map[string]struct {
		opts   []APIOption
		status int // Of /editor.
		code   models.ErrorCode
	}{
		"default":           {nil, 401, models.CodeUnauthenticated},
		"viewer":            {[]APIOption{asUser(RoleViewer)}, 403, models.CodeForbidden},
		"editor":            {[]APIOption{asUser(RoleEditor)}, 200, ""},
		"root":              {[]APIOption{asUser(RoleRoot)}, 200, ""},
		"no role":           {[]APIOption{asUser(0)}, 500, models.CodeInternalError},
		"role out of range": {[]APIOption{asUser(RoleRoot + 1)}, 500, models.CodeInternalError},
		"no user":           {[]APIOption{WithAuthenticator(fakeAuthenticator{identity: Identity{Role: RoleRoot}})}, 500, models.CodeInternalError},
		"broken":            {[]APIOption{WithAuthenticator(fakeAuthenticator{err: errors.New("database is closed")})}, 500, models.CodeInternalError},
		"zero dev":          {[]APIOption{WithAuthenticator(&InsecureDevAuthenticator{})}, 401, models.CodeUnauthenticated},
	} {
		t.Run(name, func(t *testing.T) {
			handler := newTestAPI(t, tt.opts...).NewHandler(routes)
			if recorder := send(handler, newTestRequest("GET", "/public", "")); recorder.Code != http.StatusOK {
				t.Errorf("public route: status = %d", recorder.Code)
			}
			recorder := send(handler, newTestRequest("GET", "/editor", ""))
			if tt.code == "" {
				if recorder.Code != http.StatusOK {
					t.Errorf("status = %d", recorder.Code)
				}
				return
			}
			checkError(t, recorder, tt.status, tt.code)
			if got := recorder.Header().Get("WWW-Authenticate") != ""; got != (tt.status == 401) {
				t.Errorf("WWW-Authenticate is there: %v", got)
			}
		})
	}
}

func TestIdentityReachesHandler(t *testing.T) {
	for _, isPublic := range []bool{true, false} {
		route := Route{Method: "GET", Path: "/a", IsPublic: isPublic, Handler: func(w http.ResponseWriter, req *http.Request) error {
			identity, ok := RequestIdentity(req.Context())
			if ok == isPublic || ok && identity.User != "ada" {
				t.Errorf("public %v: identity = %+v, %v", isPublic, identity, ok)
			}
			return WriteData(w, req, "ok")
		}}
		if !isPublic {
			route.Role = RoleViewer
		}
		if recorder := send(newTestAPI(t, asUser(RoleViewer)).NewHandler([]Route{route}), newTestRequest("GET", "/a", "")); recorder.Code != http.StatusOK {
			t.Errorf("public %v: status = %d", isPublic, recorder.Code)
		}
	}
}

func TestRoleIncludes(t *testing.T) {
	roles := []Role{RoleViewer, RoleEditor, RoleAdmin, RoleRoot}
	for i, role := range roles {
		for j, other := range roles {
			if got := role.Includes(other); got != (i >= j) {
				t.Errorf("%s includes %s: %v", role, other, got)
			}
		}
		if role.Includes(0) || Role(0).Includes(role) {
			t.Errorf("%s and no role include each other", role)
		}
	}
}

func TestNewInsecureDevAuthenticator(t *testing.T) {
	for _, tt := range []struct {
		isDev     bool
		addrs     []string
		isAllowed bool
	}{
		{true, []string{"127.0.0.1:8778", ""}, true},
		{true, []string{"[::1]:8778", "127.0.0.1:8779"}, true},
		{false, []string{"127.0.0.1:8778"}, false},
		{true, []string{"0.0.0.0:8778"}, false},
		{true, []string{"127.0.0.1:8778", "192.0.2.1:443"}, false},
		{true, []string{"[::]:8778"}, false},
		{true, []string{":8778"}, false},
		{true, []string{"localhost:8778"}, false},
	} {
		if _, err := NewInsecureDevAuthenticator(tt.isDev, tt.addrs...); (err == nil) != tt.isAllowed {
			t.Errorf("dev %v on %v: error = %v", tt.isDev, tt.addrs, err)
		}
	}
}

func TestInsecureDevAuthenticatorChecksEachRequest(t *testing.T) {
	authenticator, err := NewInsecureDevAuthenticator(true, "127.0.0.1:8778")
	if err != nil {
		t.Fatal(err)
	}
	handler := newTestAPI(t, WithAuthenticator(authenticator)).NewHandler([]Route{{Method: "GET", Path: "/a", Handler: answerOK, Role: RoleRoot}})
	for addr, status := range map[string]int{
		"127.0.0.1:8778": http.StatusOK,
		"192.0.2.1:8778": http.StatusUnauthorized,
		"":               http.StatusUnauthorized,
	} {
		req := newTestRequest("GET", "/a", "")
		if addr != "" {
			local := net.TCPAddrFromAddrPort(netip.MustParseAddrPort(addr))
			req = req.WithContext(context.WithValue(req.Context(), http.LocalAddrContextKey, local))
		}
		if recorder := send(handler, req); recorder.Code != status {
			t.Errorf("on %q: status = %d, want %d", addr, recorder.Code, status)
		}
	}
}

type fakeCSRFVerifier struct{ right string }

func (f fakeCSRFVerifier) VerifyCSRFToken(_ *http.Request, _ Identity, token string) error {
	if token != f.right {
		return NewError(models.CodeForbidden, "Wrong token.")
	}
	return nil
}

func TestCSRF(t *testing.T) {
	routes := []Route{
		{Method: "GET", Path: "/a", Handler: answerOK, Role: RoleViewer},
		{Method: "POST", Path: "/a", Handler: answerOK, Role: RoleViewer, IsWrite: true},
	}
	verifier := WithCSRFVerifier(fakeCSRFVerifier{"right"})
	for name, tt := range map[string]struct {
		opts       []APIOption
		hasSession bool
		method     string
		headers    []string
		status     int
	}{
		"right token":              {[]APIOption{verifier}, true, "POST", []string{"X-CSRF-Token: right"}, 200},
		"wrong token":              {[]APIOption{verifier}, true, "POST", []string{"X-CSRF-Token: wrong"}, 403},
		"no token":                 {[]APIOption{verifier}, true, "POST", nil, 403},
		"stub refuses every token": {nil, true, "POST", []string{"X-CSRF-Token: right"}, 403},
		"read":                     {nil, true, "GET", nil, 200},
		"API token":                {nil, false, "POST", nil, 200},
	} {
		t.Run(name, func(t *testing.T) {
			identity := Identity{User: "ada", Role: RoleRoot, HasSession: tt.hasSession}
			a := newTestAPI(t, append(tt.opts, WithAuthenticator(fakeAuthenticator{identity: identity}))...)
			recorder := send(a.NewHandler(routes), newTestRequest(tt.method, "/a", "", tt.headers...))
			if recorder.Code != tt.status {
				t.Errorf("status = %d, want %d", recorder.Code, tt.status)
			}
		})
	}
}

type fakeIdempotencyStore struct{ err error }

func (f fakeIdempotencyStore) FindChangeset(_ context.Context, user, key string) (string, bool, error) {
	return "cs-1", user == "ada" && key == "known", f.err
}

func TestIdempotency(t *testing.T) {
	store := WithIdempotencyStore(fakeIdempotencyStore{})
	for name, tt := range map[string]struct {
		opts   []APIOption
		role   Role
		key    string
		status int
		calls  int // Of the handler.
	}{
		"new key":                    {[]APIOption{store}, RoleRoot, "new", 200, 1},
		"known key":                  {[]APIOption{store}, RoleRoot, "known", 200, 0},
		"known key without the role": {[]APIOption{store}, RoleViewer, "known", 403, 0},
		"broken store":               {[]APIOption{WithIdempotencyStore(fakeIdempotencyStore{errors.New("closed")})}, RoleRoot, "new", 500, 0},
		"stub lets it through":       {nil, RoleRoot, "known", 200, 1},
	} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			route := Route{
				Method: "POST", Path: "/a", Role: RoleEditor, IsWrite: true, NeedsIdempotencyKey: true,
				Handler: func(w http.ResponseWriter, req *http.Request) error {
					calls++
					return WriteChange(w, req, "ok", "cs-2")
				},
			}
			recorder := send(newTestAPI(t, append(tt.opts, asUser(tt.role))...).NewHandler([]Route{route}),
				newTestRequest("POST", "/a", "", "Idempotency-Key: "+tt.key))
			if recorder.Code != tt.status || calls != tt.calls {
				t.Errorf("status %d after %d calls, want %d after %d", recorder.Code, calls, tt.status, tt.calls)
			}
			if tt.status == 200 && tt.calls == 0 && !strings.Contains(recorder.Body.String(), `"changeset":"cs-1"`) {
				t.Errorf("body = %s", recorder.Body)
			}
		})
	}
}

func TestIfMatchOnAWrite(t *testing.T) {
	handler := newTestAPI(t, asUser(RoleRoot)).NewHandler([]Route{{
		Method: "PUT", Path: "/a", Role: RoleEditor, IsWrite: true, TakesIfMatch: true,
		Handler: func(w http.ResponseWriter, req *http.Request) error {
			if err := CheckIfMatch(req, "v2"); err != nil {
				return err
			}
			SetETag(w, "v3")
			return WriteChange(w, req, "ok", "cs-1")
		},
	}})
	recorder := send(handler, newTestRequest("PUT", "/a", "", `If-Match: "v2"`))
	if recorder.Code != http.StatusOK || recorder.Header().Get("ETag") != `"v3"` {
		t.Errorf("status %d, ETag %s", recorder.Code, recorder.Header().Get("ETag"))
	}
	checkError(t, send(handler, newTestRequest("PUT", "/a", "", `If-Match: "v1"`)), http.StatusPreconditionFailed, models.CodeVersionMismatch)
}

// fakeNodes has the members node-a, which is the node under test, and node-b.
type fakeNodes struct{ primary string }

func (f fakeNodes) Primary() (string, bool)   { return f.primary, f.primary != "" }
func (f fakeNodes) IsMember(name string) bool { return name == "node-a" || name == "node-b" }

func TestRoutingToNodes(t *testing.T) {
	handlers := map[string]http.Handler{}
	for name, opts := range map[string][]APIOption{
		"alone":      nil,
		"primary":    {WithNodes(fakeNodes{"node-a"})},
		"standby":    {WithNodes(fakeNodes{"node-b"})},
		"no primary": {WithNodes(fakeNodes{""})},
	} {
		handlers[name] = newTestAPI(t, append(opts, asUser(RoleRoot))...).NewHandler([]Route{
			{Method: "GET", Path: "/read", Handler: answerOK, Role: RoleViewer},
			{Method: "POST", Path: "/write", Handler: answerOK, Role: RoleViewer, IsWrite: true},
			{Method: "POST", Path: "/login", Handler: answerOK, IsPublic: true, IsWrite: true, ServedBy: ServedByReceiver},
			{Method: "POST", Path: "/lookup", Handler: answerOK, Role: RoleViewer, ServedBy: ServedByReceiverUnlessNamed},
		})
	}
	for _, tt := range []struct {
		node, method, path, host string
		code                     models.ErrorCode // Empty if this node answers.
	}{
		{"alone", "GET", "/read", "", ""},
		{"alone", "GET", "/read", "primary", ""},
		{"alone", "GET", "/read", "self", ""},
		{"alone", "GET", "/read", "node-a", ""},
		{"alone", "GET", "/read", "node-b", models.CodeUnknownNode},
		{"alone", "POST", "/write", "", ""},
		{"alone", "POST", "/write", "self", models.CodeWriteRequiresPrimary},
		{"alone", "POST", "/write", "node-a", models.CodeWriteRequiresPrimary},
		{"alone", "POST", "/lookup", "self", ""},
		{"primary", "POST", "/write", "primary", ""},
		{"primary", "GET", "/read", "node-b", models.CodeNodeUnreachable},
		{"primary", "GET", "/read", "node-c", models.CodeUnknownNode},
		{"standby", "GET", "/read", "", models.CodeNodeUnreachable},
		{"standby", "GET", "/read", "self", ""},
		{"standby", "POST", "/write", "", models.CodeNodeUnreachable},
		{"standby", "POST", "/lookup", "", ""},
		{"standby", "POST", "/lookup", "primary", models.CodeNodeUnreachable},
		{"standby", "POST", "/login", "", ""},
		{"no primary", "GET", "/read", "", models.CodeNoPrimary},
		{"no primary", "GET", "/read", "self", ""},
		{"no primary", "POST", "/write", "", models.CodeNoPrimary},
		{"no primary", "POST", "/login", "", ""},
		{"no primary", "POST", "/login", "node-b", ""},
		{"no primary", "POST", "/lookup", "", ""},
	} {
		t.Run(tt.node+" "+tt.path+" "+tt.host, func(t *testing.T) {
			var headers []string
			if tt.host != "" {
				headers = append(headers, "X-Host: "+tt.host)
			}
			recorder := send(handlers[tt.node], newTestRequest(tt.method, tt.path, "", headers...))
			if tt.code == "" {
				if recorder.Code != http.StatusOK {
					t.Errorf("status = %d: %s", recorder.Code, recorder.Body)
				}
				return
			}
			checkError(t, recorder, errorCodes[tt.code].status, tt.code)
			if got := recorder.Header().Get("Retry-After") != ""; got != errorCodes[tt.code].isRetryable {
				t.Errorf("Retry-After is there: %v", got)
			}
		})
	}
}
