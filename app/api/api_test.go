package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/WhiZTiM/minidns/app/api/models"
)

// newTestHosts accepts example.com, the host of [httptest.NewRequest], and has fixed addresses.
func newTestHosts(t *testing.T) *AllowedHosts {
	t.Helper()
	hosts, err := NewAllowedHosts("pi", func() ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("192.0.2.1"), netip.MustParseAddr("2001:db8::1%eth0")}, nil
	}, "example.com", "198.51.100.7")
	if err != nil {
		t.Fatal(err)
	}
	return hosts
}

func newTestAPI(t *testing.T, opts ...APIOption) *API {
	t.Helper()
	a, err := NewAPI("node-a", append([]APIOption{WithHosts(newTestHosts(t))}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// newTestRequest makes a request for a path under [BasePath], with headers as "Name: value".
func newTestRequest(method, path, body string, headers ...string) *http.Request {
	req := httptest.NewRequest(method, BasePath+path, strings.NewReader(body))
	for _, header := range headers {
		name, value, _ := strings.Cut(header, ": ")
		req.Header.Add(name, value)
	}
	return req
}

func send(handler http.Handler, req *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

// checkError checks an error in the envelope and returns its message.
func checkError(t *testing.T, recorder *httptest.ResponseRecorder, status int, code models.ErrorCode) string {
	t.Helper()
	if recorder.Code != status {
		t.Errorf("status = %d, want %d", recorder.Code, status)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("content type = %q", got)
	}
	if recorder.Header().Get("X-Request-Id") == "" {
		t.Error("no X-Request-Id")
	}
	var body struct {
		C     map[string]string `json:"c"`
		Error struct {
			Code      models.ErrorCode `json:"code"`
			Message   string           `json:"message"`
			Retryable *bool            `json:"retryable"`
			Details   json.RawMessage  `json:"details"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("%v in %s", err, recorder.Body)
	}
	if body.C["p"] != "node-a" || body.C["s"] != "node-a" {
		t.Errorf("c = %v", body.C)
	}
	if body.Error.Code != code {
		t.Errorf("code = %s, want %s", body.Error.Code, code)
	}
	if body.Error.Message == "" || body.Error.Retryable == nil || !bytes.HasPrefix(body.Error.Details, []byte("{")) {
		t.Errorf("incomplete error: %s", recorder.Body)
	}
	return body.Error.Message
}

func answerOK(w http.ResponseWriter, req *http.Request) error { return WriteData(w, req, "ok") }

// fakeAuthenticator lets everybody in as one user, or refuses with err.
type fakeAuthenticator struct {
	identity Identity
	err      error
}

func (f fakeAuthenticator) Authenticate(*http.Request) (Identity, error) { return f.identity, f.err }

func asUser(role Role) APIOption {
	return WithAuthenticator(fakeAuthenticator{identity: Identity{User: "ada", Role: role}})
}

func TestUnknownPathsAndMethods(t *testing.T) {
	handler := newTestAPI(t).NewHandler([]Route{
		{Method: "GET", Path: "/lists/{id}", Handler: answerOK, IsPublic: true},
		{Method: "DELETE", Path: "/lists/{id}", Handler: answerOK, Role: RoleEditor, IsWrite: true},
		// It would conflict with a pattern for /lists/{id} without a method.
		{Method: "GET", Path: "/lists/suggested", Handler: answerOK, IsPublic: true},
	})
	for _, tt := range []struct {
		method, path string
		status       int
		code         models.ErrorCode
		allow        string
	}{
		{"GET", "/unknown", http.StatusNotFound, models.CodeNotFound, ""},
		{"POST", "/lists/1/more", http.StatusNotFound, models.CodeNotFound, ""},
		{"POST", "/lists/1", http.StatusMethodNotAllowed, models.CodeMethodNotAllowed, "DELETE, GET, HEAD"},
		{"OPTIONS", "/lists/suggested", http.StatusMethodNotAllowed, models.CodeMethodNotAllowed, "DELETE, GET, HEAD"},
		{"NONSENSE", "/lists/1", http.StatusMethodNotAllowed, models.CodeMethodNotAllowed, "DELETE, GET, HEAD"},
	} {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			recorder := send(handler, newTestRequest(tt.method, tt.path, ""))
			checkError(t, recorder, tt.status, tt.code)
			if got := recorder.Header().Get("Allow"); got != tt.allow {
				t.Errorf("Allow = %q, want %q", got, tt.allow)
			}
		})
	}
}

func TestNewAPIErrors(t *testing.T) {
	for _, name := range []string{"", "self", "Primary", "a b", "-a", strings.Repeat("a", 254)} {
		if _, err := NewAPI(name); err == nil {
			t.Errorf("node name %q was accepted", name)
		}
	}
	if _, err := NewAPI("node-a", WithMaxBodySize(0)); err == nil {
		t.Error("a size limit of 0 was accepted")
	}
}

func TestNewHandlerRefusesWrongRoutes(t *testing.T) {
	for name, route := range map[string]Route{
		"no access":           {Method: "GET", Path: "/a", Handler: answerOK},
		"public with a role":  {Method: "GET", Path: "/a", Handler: answerOK, IsPublic: true, Role: RoleRoot},
		"unknown role":        {Method: "GET", Path: "/a", Handler: answerOK, Role: RoleRoot + 1},
		"no handler":          {Method: "GET", Path: "/a", IsPublic: true},
		"no slash":            {Method: "GET", Path: "a", Handler: answerOK, IsPublic: true},
		"no method":           {Path: "/a", Handler: answerOK, IsPublic: true},
		"DELETE as a read":    {Method: "DELETE", Path: "/a", Handler: answerOK, Role: RoleRoot},
		"GET as a write":      {Method: "GET", Path: "/a", Handler: answerOK, Role: RoleRoot, IsWrite: true},
		"read with a key":     {Method: "POST", Path: "/a", Handler: answerOK, Role: RoleRoot, NeedsIdempotencyKey: true},
		"write names a node":  {Method: "POST", Path: "/a", Handler: answerOK, Role: RoleRoot, IsWrite: true, ServedBy: ServedByReceiverUnlessNamed},
		"negative size limit": {Method: "GET", Path: "/a", Handler: answerOK, IsPublic: true, MaxBodySize: -1},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("the route was accepted")
				}
			}()
			newTestAPI(t).NewHandler([]Route{route})
		})
	}
}

func TestResponses(t *testing.T) {
	const c = `{"c":{"p":"node-a","s":"node-a"},`
	for name, tt := range map[string]struct {
		handler Handler
		want    string
	}{
		"data": {answerOK, c + `"data":"ok"}`},
		"invalid UTF-8": {func(w http.ResponseWriter, req *http.Request) error {
			return WriteData(w, req, "a\xffb")
		}, c + `"data":"a` + "\ufffd" + `b"}`},
		"change": {func(w http.ResponseWriter, req *http.Request) error {
			return WriteChange(w, req, 1, "cs-42")
		}, c + `"data":1,"changeset":"cs-42","warnings":[]}`},
		"change with a warning": {func(w http.ResponseWriter, req *http.Request) error {
			return WriteChange(w, req, 1, "cs-42", models.Warning{Message: "Never used."})
		}, c + `"data":1,"changeset":"cs-42","warnings":[{"message":"Never used."}]}`},
		"list": {func(w http.ResponseWriter, req *http.Request) error {
			return WriteList(w, req, []int{1, 2}, "abc")
		}, c + `"data":[1,2],"page":{"next":"abc"}}`},
		"empty list": {func(w http.ResponseWriter, req *http.Request) error {
			return WriteList[int](w, req, nil, "")
		}, c + `"data":[],"page":{"next":""}}`},
		"fan-out": {func(w http.ResponseWriter, req *http.Request) error {
			return WriteFanOut(w, req, 1, nil)
		}, c + `"data":1,"missing":[]}`},
	} {
		t.Run(name, func(t *testing.T) {
			handler := newTestAPI(t).NewHandler([]Route{{Method: "GET", Path: "/a", Handler: tt.handler, IsPublic: true}})
			recorder := send(handler, newTestRequest("GET", "/a", ""))
			if recorder.Code != http.StatusOK || recorder.Body.String() != tt.want {
				t.Errorf("got %d %s, want %s", recorder.Code, recorder.Body, tt.want)
			}
		})
	}
}

func TestHandlerErrors(t *testing.T) {
	const secret = "disk /dev/secret is full"
	returning := func(err error) Handler {
		return func(http.ResponseWriter, *http.Request) error { return err }
	}
	var noError *Error
	for name, tt := range map[string]struct {
		handler    Handler
		status     int
		code       models.ErrorCode
		retryAfter string
		body       string // Part of it.
		isLogged   bool
	}{
		"API error": {
			handler: returning(NewNotFoundError("There is no list %d.", 7)),
			status:  404, code: models.CodeNotFound, body: "There is no list 7.",
		},
		"validation": {
			handler: returning(NewValidationError(models.Problem{Field: "answers[0].ttl", Message: "Too low."})),
			status:  400, code: models.CodeValidationFailed,
			body: `"details":{"problems":[{"field":"answers[0].ttl","message":"Too low."}]}`,
		},
		"in use": {
			handler: returning(NewInUseError("Used.", models.Dependent{Kind: "zone", ID: "example.com"})),
			status:  409, code: models.CodeInUse, body: `"details":{"used_by":[{"kind":"zone","id":"example.com"}]}`,
		},
		"own delay, rounded up": {
			handler: returning(&Error{Code: models.CodeRateLimited, Message: "Wait.", RetryAfter: 1500e6}),
			status:  429, code: models.CodeRateLimited, retryAfter: "2", body: `"retryable":true`,
		},
		"usual delay": {
			handler: returning(NewError(models.CodeNoPrimary, "Wait.")),
			status:  503, code: models.CodeNoPrimary, retryAfter: "5",
		},
		"other error": {
			handler: returning(errors.New(secret)),
			status:  500, code: models.CodeInternalError, isLogged: true,
		},
		"unknown code": {
			handler: returning(NewError("made_up", "%s", secret)),
			status:  500, code: models.CodeInternalError, isLogged: true,
		},
		"nil in an error": {
			handler: returning(noError),
			status:  500, code: models.CodeInternalError, isLogged: true,
		},
		"no answer": {
			handler: returning(nil),
			status:  500, code: models.CodeInternalError, isLogged: true,
		},
		"value that is not JSON": {
			handler: func(w http.ResponseWriter, req *http.Request) error {
				SetETag(w, "1")
				return WriteData(w, req, func() {})
			},
			status: 500, code: models.CodeInternalError, isLogged: true,
		},
		"details that are not JSON": {
			handler: returning(&Error{Code: models.CodeInUse, Message: "Used.", Details: func() {}}),
			status:  409, code: models.CodeInUse, isLogged: true,
		},
		"panic": {
			handler: func(http.ResponseWriter, *http.Request) error { panic(secret) },
			status:  500, code: models.CodeInternalError, isLogged: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			var log bytes.Buffer
			a := newTestAPI(t, WithLogger(slog.New(slog.NewTextHandler(&log, nil))))
			recorder := send(a.NewHandler([]Route{{Method: "GET", Path: "/a", Handler: tt.handler, IsPublic: true}}), newTestRequest("GET", "/a", ""))
			checkError(t, recorder, tt.status, tt.code)
			if got := recorder.Header().Get("Retry-After"); got != tt.retryAfter {
				t.Errorf("Retry-After = %q, want %q", got, tt.retryAfter)
			}
			if got := recorder.Header().Get("ETag"); got != "" {
				t.Errorf("ETag = %q on an error", got)
			}
			if body := recorder.Body.String(); !strings.Contains(body, tt.body) || strings.Contains(body, "secret") {
				t.Errorf("body = %s", body)
			}
			if got := strings.Contains(log.String(), "level=ERROR"); got != tt.isLogged {
				t.Errorf("logged as an error: %v, want %v: %s", got, tt.isLogged, &log)
			}
		})
	}
}

// Once a part of the answer is sent, only cutting the connection tells the client that it is not whole.
func TestErrorAfterTheStart(t *testing.T) {
	for name, fail := range map[string]func() error{
		"error":           func() error { return errors.New("late") },
		"API error":       func() error { return NewNotFoundError("Late.") },
		"panic":           func() error { panic("late") },
		"ErrAbortHandler": func() error { panic(http.ErrAbortHandler) },
	} {
		t.Run(name, func(t *testing.T) {
			handler := newTestAPI(t).NewHandler([]Route{{
				Method: "GET", Path: "/a", IsPublic: true,
				Handler: func(w http.ResponseWriter, _ *http.Request) error {
					io.WriteString(w, "part")
					if err := http.NewResponseController(w).Flush(); err != nil {
						t.Error(err)
					}
					return fail()
				},
			}})
			server := httptest.NewServer(handler)
			defer server.Close()
			resp, err := server.Client().Get(server.URL + BasePath + "/a")
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if body, err := io.ReadAll(resp.Body); err == nil {
				t.Errorf("the answer looks whole: %q", body)
			}
		})
	}
}

func TestErrorCodes(t *testing.T) {
	for code, info := range errorCodes {
		if info.status < 400 || info.status > 599 {
			t.Errorf("%s has status %d", code, info.status)
		}
		if info.isRetryable != (info.retryAfter > 0) {
			t.Errorf("%s: retryable is %v, but the delay is %v", code, info.isRetryable, info.retryAfter)
		}
	}
}
