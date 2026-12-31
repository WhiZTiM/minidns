package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/WhiZTiM/minidns/app/api/models"
)

func TestHostCheck(t *testing.T) {
	handler := newTestAPI(t).NewHandler([]Route{{Method: "GET", Path: "/a", Handler: answerOK, IsPublic: true}})
	for host, isAllowed := range map[string]bool{
		"localhost":                   true,
		"LocalHost.:8778":             true,
		"127.0.0.1:8778":              true,
		"127.8.9.1":                   true,
		"[::1]:8778":                  true,
		"[::1]":                       true,
		"[::ffff:127.0.0.1]:1":        true,
		"192.0.2.1:80":                true,
		"[2001:db8::1]:443":           true,
		"198.51.100.7":                true,
		"pi":                          true,
		"PI.local:80":                 true,
		"example.com":                 true,
		"example.com:":                true,
		"":                            false,
		".":                           false,
		"evil.example":                false,
		"localhost.evil.example":      false,
		"evil.example:80:localhost":   false,
		"sub.example.com":             false,
		"192.0.2.2":                   false,
		"0.0.0.0":                     false,
		"[2001:db8::2]":               false,
		"[::1":                        false,
		"[::1]x":                      false,
		"[localhost]":                 false,
		"::1":                         false,
		"localhost:80a":               false,
		"localhost@evil.example":      false,
		"localhost\x00":               false,
		strings.Repeat("a", 5000):     false,
		"127.0.0.1.evil.example:8778": false,
	} {
		t.Run(host[:min(len(host), 40)], func(t *testing.T) {
			// Paths that do not exist are checked too.
			for path, status := range map[string]int{"/a": http.StatusOK, "/unknown": http.StatusNotFound} {
				req := newTestRequest("GET", path, "")
				req.Host = host
				recorder := send(handler, req)
				if isAllowed {
					if recorder.Code != status {
						t.Errorf("status = %d, want %d", recorder.Code, status)
					}
					continue
				}
				if message := checkError(t, recorder, http.StatusForbidden, models.CodeForbidden); !strings.Contains(message, "--http-allowed-host") {
					t.Errorf("message = %q", message)
				}
			}
		})
	}
}

func TestAllowedHostsErrors(t *testing.T) {
	for _, entry := range []string{"", "example.com:80", "http://example.com", "*.example.com", "a b", "[::1]"} {
		if _, err := NewAllowedHosts("", nil, entry); err == nil {
			t.Errorf("%q was accepted", entry)
		}
	}
}

func TestSystemAllowedHosts(t *testing.T) {
	hosts, err := NewSystemAllowedHosts()
	if err != nil {
		t.Fatal(err)
	}
	addrs, err := interfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, addr := range addrs {
		if !hosts.IsOwnHost(addr.String()) {
			t.Errorf("%s is refused", addr)
		}
	}
	if hosts.IsOwnHost("192.0.2.1") {
		t.Error("192.0.2.1 is accepted")
	}
}

func TestOriginCheck(t *testing.T) {
	handler := newTestAPI(t, asUser(RoleRoot)).NewHandler([]Route{
		{Method: "GET", Path: "/a", Handler: answerOK, IsPublic: true},
		{Method: "POST", Path: "/a", Handler: answerOK, Role: RoleRoot, IsWrite: true},
	})
	for name, tt := range map[string]struct {
		method    string
		headers   []string
		isAllowed bool
	}{
		"read from another site":  {"GET", []string{"Origin: http://evil.example", "Sec-Fetch-Site: cross-site"}, true},
		"not a browser":           {"POST", nil, true},
		"same origin":             {"POST", []string{"Origin: http://example.com"}, true},
		"same origin, new":        {"POST", []string{"Origin: http://example.com", "Sec-Fetch-Site: same-origin"}, true},
		"another site":            {"POST", []string{"Origin: http://evil.example"}, false},
		"another port":            {"POST", []string{"Origin: http://example.com:81"}, false},
		"hidden origin":           {"POST", []string{"Origin: null"}, false},
		"cross-site":              {"POST", []string{"Sec-Fetch-Site: cross-site"}, false},
		"another name, same site": {"POST", []string{"Sec-Fetch-Site: same-site"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			recorder := send(handler, newTestRequest(tt.method, "/a", "", tt.headers...))
			if tt.isAllowed {
				if recorder.Code != http.StatusOK {
					t.Errorf("status = %d: %s", recorder.Code, recorder.Body)
				}
				return
			}
			checkError(t, recorder, http.StatusForbidden, models.CodeForbidden)
		})
	}
}

func FuzzSplitHostHeader(f *testing.F) {
	for _, seed := range []string{"localhost:80", "[::1]:80", "[", "]", ":", "[]:", "a:b:c"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, header string) {
		host, ok := splitHostHeader(header)
		if ok && (host == "" || strings.ContainsAny(host, "[]") && !strings.ContainsAny(header, "[]")) {
			t.Errorf("%q gave %q", header, host)
		}
	})
}
