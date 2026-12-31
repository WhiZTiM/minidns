package api

import (
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/WhiZTiM/minidns/app/api/models"
)

const (
	maxIfMatchLength = 1024
	maxIfMatchTags   = 16
)

// ETag returns the strong entity tag of a version of a resource, with its quotes. Characters that a tag cannot have
// are escaped.
func ETag(version string) string { return `"` + url.PathEscape(version) + `"` }

// SetETag sets the ETag header to a version of the resource that the response holds.
func SetETag(w http.ResponseWriter, version string) { w.Header().Set("ETag", ETag(version)) }

// IfMatch is the value of an If-Match header. The zero value means that there was none.
type IfMatch struct {
	isAny bool     // It was "*".
	tags  []string // With their quotes, and W/ if they are weak.
}

// IsPresent reports whether the client sent the header.
func (m IfMatch) IsPresent() bool { return m.isAny || len(m.tags) > 0 }

// Matches reports whether a resource with this tag may be changed. As RFC 9110 requires, a weak tag never matches.
// Without the header everything does.
func (m IfMatch) Matches(etag string) bool {
	if !m.IsPresent() || m.isAny {
		return true
	}
	return !strings.HasPrefix(etag, "W/") && slices.Contains(m.tags, etag)
}

// CheckIfMatch refuses a write if the resource is no longer at the version that the client read. Call it in the
// transaction that makes the change. For a resource that does not exist, return [NewNotFoundError] instead.
func CheckIfMatch(req *http.Request, currentVersion string) error {
	if RequestHeaders(req.Context()).IfMatch.Matches(ETag(currentVersion)) {
		return nil
	}
	return NewError(models.CodeVersionMismatch, "This was changed since you read it. Read it again, then repeat your change.")
}

// parseIfMatch reads "*" or a list of tags. The lines of a header that appears twice count as one list.
func parseIfMatch(values []string) (IfMatch, error) {
	rest := strings.Join(values, ",")
	if len(rest) > maxIfMatchLength {
		return IfMatch{}, NewInvalidRequestError("If-Match is longer than %d bytes.", maxIfMatchLength)
	}
	rest = trimHeaderSpace(rest)
	if rest == "*" {
		return IfMatch{isAny: true}, nil
	}

	invalid := NewInvalidRequestError(`If-Match must be "*" or entity tags in double quotes, separated by commas.`)
	var match IfMatch
	for {
		tag, after, ok := cutEntityTag(rest)
		if !ok {
			return IfMatch{}, invalid
		}
		match.tags = append(match.tags, tag)
		if len(match.tags) > maxIfMatchTags {
			return IfMatch{}, NewInvalidRequestError("If-Match has more than %d entity tags.", maxIfMatchTags)
		}
		after = trimHeaderSpace(after)
		if after == "" {
			return match, nil
		}
		if after[0] != ',' {
			return IfMatch{}, invalid
		}
		rest = trimHeaderSpace(after[1:])
	}
}

// cutEntityTag returns the tag at the start of s, and what comes after it.
func cutEntityTag(s string) (tag, after string, ok bool) {
	start := 0
	if strings.HasPrefix(s, "W/") {
		start = 2
	}
	if start >= len(s) || s[start] != '"' {
		return "", "", false
	}
	for i := start + 1; i < len(s); i++ {
		switch c := s[i]; {
		case c == '"':
			return s[:i+1], s[i+1:], true
		case c <= ' ' || c == 0x7f:
			return "", "", false
		}
	}
	return "", "", false
}

func trimHeaderSpace(s string) string { return strings.Trim(s, " \t") }
