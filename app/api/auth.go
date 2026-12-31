package api

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"

	"github.com/WhiZTiM/minidns/app/api/models"
)

// Role is what a user may do. Each role includes those before it, as in RFC 0013. The zero value is no role.
type Role int

const (
	RoleViewer Role = iota + 1
	RoleEditor
	RoleAdmin
	RoleRoot
)

func (r Role) isValid() bool { return r >= RoleViewer && r <= RoleRoot }

// Includes reports whether r can do everything that other can.
func (r Role) Includes(other Role) bool { return r.isValid() && other.isValid() && r >= other }

// String returns the name of the role in the API.
func (r Role) String() string {
	switch r {
	case RoleViewer:
		return "viewer"
	case RoleEditor:
		return "editor"
	case RoleAdmin:
		return "admin"
	case RoleRoot:
		return "root"
	default:
		return fmt.Sprintf("Role(%d)", int(r))
	}
}

// Identity is who sent a request.
type Identity struct {
	User string
	// Role is what the request may do. For an API token it is the lower one of the token's and its user's.
	Role Role
	// HasSession is set if a cookie signed the user in. The browser adds it by itself, so a write needs X-CSRF-Token.
	HasSession bool
}

// Authenticator finds out who sent a request.
type Authenticator interface {
	// Authenticate returns an [*Error] with [models.CodeUnauthenticated] if the request has no valid session or token. Any
	// other error also refuses the request. [RequestHeaders] has the token of the Authorization header.
	Authenticate(req *http.Request) (Identity, error)
}

// refusingAuthenticator is a STUB: it accepts nobody. The sessions and API tokens of RFC 0013 will replace it.
type refusingAuthenticator struct{}

func (refusingAuthenticator) Authenticate(*http.Request) (Identity, error) {
	return Identity{}, NewError(models.CodeUnauthenticated, "Sign in first. This version of minidns has no way to do that yet.")
}

// InsecureDevAuthenticator is a STUB that takes everybody for root. It exists only for development until people can
// sign in, and [NewInsecureDevAuthenticator] is the only way to get one that works.
type InsecureDevAuthenticator struct{ isAllowed bool }

// NewInsecureDevAuthenticator fails unless the server runs in development mode and every address that it listens on is
// a loopback address, given as host:port with an IP address. Empty addresses are not listened on.
func NewInsecureDevAuthenticator(isDev bool, listenAddrs ...string) (*InsecureDevAuthenticator, error) {
	if !isDev {
		return nil, errors.New("the server does not run in development mode")
	}
	for _, addr := range listenAddrs {
		if addr == "" {
			continue
		}
		if parsed, err := netip.ParseAddrPort(addr); err != nil || !parsed.Addr().Unmap().IsLoopback() {
			return nil, fmt.Errorf("%s is not a loopback IP address and port", addr)
		}
	}
	return &InsecureDevAuthenticator{isAllowed: true}, nil
}

// Authenticate implements [Authenticator]. It checks again that the client connected to a loopback address.
func (a *InsecureDevAuthenticator) Authenticate(req *http.Request) (Identity, error) {
	if !a.isAllowed || !isOnLoopback(req) {
		return Identity{}, NewError(models.CodeUnauthenticated, "Development mode only accepts requests on a loopback address.")
	}
	return Identity{User: "insecure-dev", Role: RoleRoot}, nil
}

func isOnLoopback(req *http.Request) bool {
	addr, ok := req.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok {
		return false
	}
	parsed, err := netip.ParseAddrPort(addr.String())
	return err == nil && parsed.Addr().Unmap().IsLoopback()
}

// CSRFVerifier checks the token that proves that a write made with a session cookie comes from the web UI.
type CSRFVerifier interface {
	// VerifyCSRFToken returns an error unless token belongs to the session of the request. The syntax was checked.
	VerifyCSRFToken(req *http.Request, identity Identity, token string) error
}

// refusingCSRFVerifier is a STUB: no token is right. The check against the session will replace it.
type refusingCSRFVerifier struct{}

func (refusingCSRFVerifier) VerifyCSRFToken(*http.Request, Identity, string) error {
	return NewError(models.CodeForbidden, "X-CSRF-Token does not belong to this session.")
}
