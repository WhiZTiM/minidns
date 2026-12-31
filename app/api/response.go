package api

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/WhiZTiM/minidns/app/api/models"
)

// responseRecorder remembers what was sent, for the log and to know whether an error can still be answered.
type responseRecorder struct {
	http.ResponseWriter
	status int // Zero until the response has started.
	bytes  int64
}

func (r *responseRecorder) hasStarted() bool { return r.status != 0 }

// WriteHeader implements [http.ResponseWriter].
func (r *responseRecorder) WriteHeader(status int) {
	// The other statuses below 200 come before the response.
	if !r.hasStarted() && (status >= http.StatusOK || status == http.StatusSwitchingProtocols) {
		r.status = status
	}
	r.ResponseWriter.WriteHeader(status)
}

// Write implements [http.ResponseWriter].
func (r *responseRecorder) Write(p []byte) (int, error) {
	if !r.hasStarted() {
		r.status = http.StatusOK
	}
	n, err := r.ResponseWriter.Write(p)
	r.bytes += int64(n)
	return n, err
}

// Unwrap is for [http.ResponseController].
func (r *responseRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

// WriteData answers a read.
func WriteData[T any](w http.ResponseWriter, req *http.Request, data T) error {
	return writeJSON(w, http.StatusOK, models.Envelope[T]{
		Cluster: clusterInfoOf(req),
		Data:    data,
	})
}

// WriteChange answers a write that succeeded, with the ID of the changeset that it produced.
func WriteChange[T any](w http.ResponseWriter, req *http.Request, data T, changeset string, warnings ...models.Warning) error {
	return writeJSON(w, http.StatusOK, models.WriteEnvelope[T]{
		Cluster:   clusterInfoOf(req),
		Data:      data,
		Changeset: changeset,
		Warnings:  warnings,
	})
}

// WriteList answers with one page of a list. next is the cursor of the next page, or empty on the last one.
func WriteList[T any](w http.ResponseWriter, req *http.Request, data []T, next string) error {
	return writeJSON(w, http.StatusOK, models.ListEnvelope[T]{
		Cluster: clusterInfoOf(req),
		Data:    data,
		Page:    models.Page{Next: next},
	})
}

// WriteFanOut answers with data from several nodes. missing names those that did not answer.
func WriteFanOut[T any](w http.ResponseWriter, req *http.Request, data T, missing []string) error {
	return writeJSON(w, http.StatusOK, models.FanOutEnvelope[T]{
		Cluster: clusterInfoOf(req),
		Data:    data,
		Missing: missing,
	})
}

// writeJSON sends nothing if value cannot be encoded, so that the caller can still answer with an error. A nil slice
// becomes an empty list.
func writeJSON(w http.ResponseWriter, status int, value any) error {
	// Text from outside, such as the name of a device, may have invalid UTF-8, which is replaced.
	body, err := json.Marshal(value, jsontext.AllowInvalidUTF8(true), json.Deterministic(true))
	if err != nil {
		return fmt.Errorf("encode the response: %w", err)
	}
	header := w.Header()
	header.Set("Content-Type", "application/json")
	header.Set("Content-Length", strconv.Itoa(len(body)))
	header.Set("Cache-Control", "no-store")
	header.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	// If this fails, the client is gone.
	_, _ = w.Write(body)
	return nil
}

func (a *API) logFault(req *http.Request, err error) {
	state := stateOf(req)
	attrs := []any{"request_id", state.requestID, "route", state.routeName(), "error", err}
	if panicked, ok := errors.AsType[*panicError](err); ok {
		attrs = append(attrs, "stack", string(panicked.stack))
	} else if req.Context().Err() != nil {
		return // The client left, and the error most likely comes from that.
	}
	a.logger.Error("API request failed", attrs...)
}

// writeError is the only place where an error leaves the API.
func (a *API) writeError(w http.ResponseWriter, req *http.Request, err error) {
	apiErr, isFault := toAPIError(err)
	state := stateOf(req)
	state.errorCode = apiErr.Code
	if isFault {
		a.logFault(req, err)
	}
	if state.response != nil && state.response.hasStarted() {
		// Cut the connection, or the client would take what it has for the whole answer.
		panic(http.ErrAbortHandler)
	}

	info := errorCodes[apiErr.Code]
	header := w.Header()
	for _, name := range []string{"Content-Encoding", "Content-Range", "ETag", "Last-Modified"} {
		header.Del(name) // They were set for the answer that failed.
	}
	if info.isRetryable {
		delay := apiErr.RetryAfter
		if delay <= 0 {
			delay = info.retryAfter
		}
		// Rounded up, so that nobody comes back too early.
		header.Set("Retry-After", strconv.FormatInt(int64((delay+time.Second-1)/time.Second), 10))
	}
	if apiErr.Code == models.CodeUnauthenticated {
		header.Set("WWW-Authenticate", "Bearer") // RFC 9110 requires it.
	}

	envelope := models.ErrorEnvelope{
		Cluster: state.cluster,
		Error: models.ErrorBody{
			Code:        apiErr.Code,
			Message:     apiErr.Message,
			IsRetryable: info.isRetryable,
			Details:     apiErr.Details,
		},
	}
	if envelope.Error.Details == nil {
		envelope.Error.Details = struct{}{}
	}
	if err := writeJSON(w, info.status, envelope); err != nil {
		a.logger.Error("the details of an error cannot be encoded", "request_id", state.requestID, "error", err)
		envelope.Error.Details = struct{}{}
		_ = writeJSON(w, info.status, envelope) // Cannot fail: only texts and a bool are left.
	}
}
