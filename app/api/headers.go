package api

import (
	"net/http"
	"strings"

	"github.com/WhiZTiM/minidns/app/api/models"
)

const (
	headerHost           = "X-Host"
	headerIdempotencyKey = "Idempotency-Key"
	headerCSRFToken      = "X-CSRF-Token"
	headerRequestID      = "X-Request-Id"

	maxNodeNameLength       = 253 // As a DNS name, because a certificate has the name of its node as one.
	maxIdempotencyKeyLength = 128
	maxTokenLength          = 512
)

// The values of X-Host that are not the name of a node.
const (
	hostPrimary = "primary"
	hostSelf    = "self"
)

// Headers are the request headers of RFC 0008, after their syntax was checked.
type Headers struct {
	Host           string // Which node should answer: "primary", "self" or a node name. Empty if there is none.
	IdempotencyKey string // Empty if there is none.
	IfMatch        IfMatch
	BearerToken    string // Empty if there is none. A secret: never log it.
	CSRFToken      string // Empty if there is none. A secret: never log it.
}

// parseHeaders checks every header, on reads too, so that a mistake never passes unnoticed.
func parseHeaders(header http.Header, route *Route) (Headers, error) {
	var headers Headers

	value, isPresent, err := readSingleHeader(header, headerHost)
	if err != nil {
		return Headers{}, err
	}
	if isPresent {
		if value != hostPrimary && value != hostSelf && !IsNodeName(value) {
			return Headers{}, NewInvalidRequestError(`X-Host must be "primary", "self" or the name of a node.`)
		}
		headers.Host = value
	}

	value, isPresent, err = readSingleHeader(header, headerIdempotencyKey)
	if err != nil {
		return Headers{}, err
	}
	if isPresent {
		if !isIdempotencyKey(value) {
			return Headers{}, NewInvalidRequestError("Idempotency-Key must have 1 to %d letters, digits or characters of \"-_.:\".",
				maxIdempotencyKeyLength)
		}
		headers.IdempotencyKey = value
	} else if route.NeedsIdempotencyKey {
		return Headers{}, NewInvalidRequestError("Idempotency-Key is missing. Send a new one with each change, and the same one with a retry.")
	}

	if values := header.Values("If-Match"); len(values) > 0 {
		if headers.IfMatch, err = parseIfMatch(values); err != nil {
			return Headers{}, err
		}
		if route.IsWrite && !route.TakesIfMatch {
			// Ignoring it could overwrite what the client meant to protect.
			return Headers{}, NewInvalidRequestError("If-Match is not supported here.")
		}
	}

	value, isPresent, err = readSingleHeader(header, "Authorization")
	if err != nil {
		return Headers{}, err
	}
	if isPresent {
		if headers.BearerToken, err = parseBearerToken(value); err != nil {
			return Headers{}, err
		}
	}

	value, isPresent, err = readSingleHeader(header, headerCSRFToken)
	if err != nil {
		return Headers{}, err
	}
	if isPresent {
		if !isToken(value) {
			return Headers{}, NewInvalidRequestError("X-CSRF-Token is not a valid token.")
		}
		headers.CSRFToken = value
	}
	return headers, nil
}

// readSingleHeader refuses a header that appears twice, because two readers could each choose another one.
func readSingleHeader(header http.Header, name string) (value string, isPresent bool, err error) {
	switch values := header.Values(name); len(values) {
	case 0:
		return "", false, nil
	case 1:
		return values[0], true, nil
	default:
		return "", false, NewInvalidRequestError("%s appears more than once.", name)
	}
}

func parseBearerToken(value string) (string, error) {
	scheme, token, _ := strings.Cut(value, " ")
	token = strings.TrimLeft(token, " ")
	if !strings.EqualFold(scheme, "Bearer") || !isToken(token) {
		return "", NewError(models.CodeUnauthenticated, `Authorization must be "Bearer" and an API token.`)
	}
	return token, nil
}

// IsNodeName reports whether name can be the name of a node: 1 to 253 ASCII letters, digits, dots, hyphens and
// underscores, with a letter or digit at both ends. "primary" and "self" are reserved, however they are written. The
// ID of a node, which is a hash in hexadecimal, has the same form.
//
// PROPOSED: RFC 0005 reserves the two words, but does not say what a name may contain.
func IsNodeName(name string) bool {
	if len(name) == 0 || len(name) > maxNodeNameLength ||
		strings.EqualFold(name, hostPrimary) || strings.EqualFold(name, hostSelf) {
		return false
	}
	return isMadeOf(name, "-._") && isAlphanumeric(name[0]) && isAlphanumeric(name[len(name)-1])
}

func isIdempotencyKey(key string) bool {
	return len(key) > 0 && len(key) <= maxIdempotencyKeyLength && isMadeOf(key, "-_.:")
}

// isToken follows the syntax of a bearer token in RFC 6750, with a limit.
func isToken(token string) bool {
	content := strings.TrimRight(token, "=")
	return len(token) <= maxTokenLength && len(content) > 0 && isMadeOf(content, "-._~+/")
}

// isMadeOf reports whether s has only ASCII letters, digits and the characters of others.
func isMadeOf(s, others string) bool {
	for i := range len(s) {
		if !isAlphanumeric(s[i]) && strings.IndexByte(others, s[i]) < 0 {
			return false
		}
	}
	return true
}

func isAlphanumeric(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || isDigit(c)
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

func isAllDigits(s string) bool {
	for i := range len(s) {
		if !isDigit(s[i]) {
			return false
		}
	}
	return s != ""
}
