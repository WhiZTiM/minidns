package api

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
)

// BasePath is in front of the path of every [Route].
const BasePath = "/api/v1"

// Handler answers a request, or returns an error and writes nothing. Return an [*Error] for what the client should
// know. Any other error is logged, and the client only learns that something went wrong.
type Handler func(w http.ResponseWriter, req *http.Request) error

// ServedBy says which node answers a route.
type ServedBy int

const (
	// ServedByPrimary is for replicated data. A read may name another node in X-Host, and a write may not.
	ServedByPrimary ServedBy = iota
	// ServedByReceiver is for what must work without a primary. X-Host does not change it.
	ServedByReceiver
	// ServedByReceiverUnlessNamed is for reads that make most sense at the node that got them, such as a DNS lookup.
	ServedByReceiverUnlessNamed
)

// Route is one operation of the API. Exactly one of IsPublic and Role must be set, so that a route is never open by
// omission.
type Route struct {
	Method  string
	Path    string // Under [BasePath], in the syntax of [http.ServeMux] and of the description, such as "/dns/zones/{zone}".
	Handler Handler

	IsPublic bool // Answers without signing in.
	Role     Role // The lowest role that may use it.

	IsWrite             bool // Changes something. Must be set for PUT, PATCH and DELETE.
	NeedsIdempotencyKey bool // Refuses a write without Idempotency-Key.
	TakesIfMatch        bool // The handler calls [CheckIfMatch]. Other writes refuse the header.

	ServedBy    ServedBy
	MaxBodySize int64 // In bytes. Zero means the limit of the [API].
}

// Pattern returns the route as [http.ServeMux] takes it.
func (r Route) Pattern() string { return r.Method + " " + BasePath + r.Path }

var routeMethods = []string{
	http.MethodGet,
	http.MethodPost,
	http.MethodPut,
	http.MethodPatch,
	http.MethodDelete,
}

// check finds mistakes in the table of routes.
func (r Route) check() error {
	mustWrite := r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete
	switch {
	case !slices.Contains(routeMethods, r.Method):
		return fmt.Errorf("the method must be one of %v", routeMethods)
	case !strings.HasPrefix(r.Path, "/"):
		return fmt.Errorf("the path must start with a slash")
	case r.Handler == nil:
		return fmt.Errorf("there is no handler")
	case r.IsPublic == (r.Role != 0):
		return fmt.Errorf("it must either be public or have a role")
	case r.Role != 0 && !r.Role.isValid():
		return fmt.Errorf("the role is unknown")
	case mustWrite && !r.IsWrite, r.Method == http.MethodGet && r.IsWrite:
		return fmt.Errorf("IsWrite does not fit the method")
	case !r.IsWrite && (r.NeedsIdempotencyKey || r.TakesIfMatch):
		return fmt.Errorf("only a write takes Idempotency-Key or If-Match")
	case r.IsWrite && r.ServedBy == ServedByReceiverUnlessNamed:
		return fmt.Errorf("a write cannot name a node")
	case r.MaxBodySize < 0:
		return fmt.Errorf("the size limit is negative")
	}
	return nil
}
