package api

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/WhiZTiM/minidns/app/api/models"
)

// clusterRetryDelay is what Retry-After says while the cluster is likely to recover by itself.
const clusterRetryDelay = 5 * time.Second

type codeInfo struct {
	status      int
	isRetryable bool          // The same request may succeed later without any change.
	retryAfter  time.Duration // Unless the error has its own. Zero leaves the header out.
}

var errorCodes = map[models.ErrorCode]codeInfo{
	models.CodeInvalidRequest:       {status: http.StatusBadRequest},
	models.CodeValidationFailed:     {status: http.StatusBadRequest},
	models.CodeUnauthenticated:      {status: http.StatusUnauthorized},
	models.CodeForbidden:            {status: http.StatusForbidden},
	models.CodeSafeMode:             {status: http.StatusForbidden},
	models.CodeNotFound:             {status: http.StatusNotFound},
	models.CodeUnknownNode:          {status: http.StatusNotFound},
	models.CodeConflictUnresolved:   {status: http.StatusConflict},
	models.CodeWriteRequiresPrimary: {status: http.StatusConflict},
	models.CodeInUse:                {status: http.StatusConflict},
	models.CodeVersionMismatch:      {status: http.StatusPreconditionFailed},
	models.CodeTooLarge:             {status: http.StatusRequestEntityTooLarge},
	models.CodeRateLimited:          {status: http.StatusTooManyRequests, isRetryable: true, retryAfter: time.Minute},
	models.CodeNoPrimary:            {status: http.StatusServiceUnavailable, isRetryable: true, retryAfter: clusterRetryDelay},
	models.CodeNodeUnreachable:      {status: http.StatusServiceUnavailable, isRetryable: true, retryAfter: clusterRetryDelay},
	models.CodeHalted:               {status: http.StatusServiceUnavailable}, // Somebody has to clear the condition.

	models.CodeMethodNotAllowed:     {status: http.StatusMethodNotAllowed},
	models.CodeUnsupportedMediaType: {status: http.StatusUnsupportedMediaType},
	models.CodeInternalError:        {status: http.StatusInternalServerError},
}

// Error is an error that the client may see. A [Handler] returns it, and any other error becomes
// [models.CodeInternalError] with a message that says nothing about the cause.
type Error struct {
	Code       models.ErrorCode
	Message    string        // For people. Never the text of an error from inside the server.
	Details    any           // Encoded as a JSON object. Nil becomes an empty one.
	RetryAfter time.Duration // Replaces the usual delay of the code. Zero keeps it.
}

// NewError returns an error with a code and a message for people.
func NewError(code models.ErrorCode, format string, args ...any) *Error {
	return &Error{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
	}
}

// NewInvalidRequestError is for a request that cannot be understood. For values that a form can correct, use
// [NewValidationError].
func NewInvalidRequestError(format string, args ...any) *Error {
	return NewError(models.CodeInvalidRequest, format, args...)
}

// NewNotFoundError is for an item in the path that does not exist.
func NewNotFoundError(format string, args ...any) *Error {
	return NewError(models.CodeNotFound, format, args...)
}

// NewValidationError is for values that are understood but not allowed.
func NewValidationError(problems ...models.Problem) *Error {
	e := NewError(models.CodeValidationFailed, "Some values are not valid.")
	e.Details = models.ValidationDetails{Problems: problems}
	return e
}

// NewInUseError is for an item that cannot be removed because others depend on it.
func NewInUseError(message string, usedBy ...models.Dependent) *Error {
	return &Error{
		Code:    models.CodeInUse,
		Message: message,
		Details: models.InUseDetails{UsedBy: usedBy},
	}
}

// Error implements the error interface.
func (e *Error) Error() string { return string(e.Code) + ": " + e.Message }

// toAPIError returns the error to show the client, and whether err is a fault of the server that has to be logged.
func toAPIError(err error) (apiErr *Error, isFault bool) {
	if errors.As(err, &apiErr) && apiErr != nil {
		if _, ok := errorCodes[apiErr.Code]; ok {
			return apiErr, apiErr.Code == models.CodeInternalError
		}
	}
	return NewError(models.CodeInternalError, "Something went wrong in the server. Its log has the reason."), true
}
