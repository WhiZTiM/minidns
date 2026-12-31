package api

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// descriptionGzip is openapi.gen.json, compressed. `make api` writes both.
//
//go:embed openapi.gen.json.gz
var descriptionGzip []byte

var descriptionVersion = hashDescription()

func hashDescription() string {
	sum := sha256.Sum256(descriptionGzip)
	return hex.EncodeToString(sum[:16])
}

// NewDescriptionHandler returns the handler for GET /api/v1/openapi.json. It answers without signing in, because the
// description holds nothing secret.
func NewDescriptionHandler() http.Handler {
	return http.HandlerFunc(serveDescription)
}

// serveDescription writes the OpenAPI description of the API. For the few clients that do not accept gzip it is
// unpacked each time, instead of being kept in memory.
func serveDescription(w http.ResponseWriter, req *http.Request) {
	body, etag := descriptionGzip, `"`+descriptionVersion+`-gzip"`
	isGzip := acceptsGzip(req.Header.Values("Accept-Encoding"))
	if !isGzip {
		var err error
		if body, err = unpackDescription(); err != nil {
			writeDescriptionError(w)
			return
		}
		etag = `"` + descriptionVersion + `"`
	}

	header := w.Header()
	header.Set("Content-Type", "application/json")
	header.Set("Vary", "Accept-Encoding")
	header.Set("Cache-Control", "no-cache") // A copy may be kept, but it is checked before it is used.
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("ETag", etag)
	if isGzip {
		header.Set("Content-Encoding", "gzip")
	}
	// It also answers HEAD, If-None-Match and Range.
	http.ServeContent(w, req, "", time.Time{}, bytes.NewReader(body))
}

// writeDescriptionError has the envelope of RFC 0008, but the RFC has no code for a fault of the server, and the names
// of the nodes are not known here.
func writeDescriptionError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	// Too late to tell the client if this fails.
	_, _ = io.WriteString(w, `{"c":{"p":"","s":""},"error":{"code":"internal_error",`+
		`"message":"The description of the API is damaged.","retryable":false,"details":{}}}`)
}

func unpackDescription() ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(descriptionGzip))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(reader)
}

// acceptsGzip reads the values of Accept-Encoding. "gzip" counts for more than "*", and a quality of 0 is a refusal.
func acceptsGzip(values []string) bool {
	isAnyAccepted := false
	for entry := range strings.SplitSeq(strings.Join(values, ","), ",") {
		coding, parameter, _ := strings.Cut(entry, ";")
		isAccepted := true
		if name, value, ok := strings.Cut(parameter, "="); ok && strings.EqualFold(strings.TrimSpace(name), "q") {
			quality, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			isAccepted = err == nil && quality > 0
		}
		switch strings.ToLower(strings.TrimSpace(coding)) {
		case "gzip":
			return isAccepted
		case "*":
			isAnyAccepted = isAccepted
		}
	}
	return isAnyAccepted
}
