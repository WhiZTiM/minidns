package models

// ErrorCode says what went wrong, for programs. A code never changes its meaning.
type ErrorCode string

// The codes of RFC 0008.
const (
	CodeInvalidRequest       ErrorCode = "invalid_request"
	CodeValidationFailed     ErrorCode = "validation_failed"
	CodeUnauthenticated      ErrorCode = "unauthenticated"
	CodeForbidden            ErrorCode = "forbidden"
	CodeSafeMode             ErrorCode = "safe_mode"
	CodeNotFound             ErrorCode = "not_found"
	CodeUnknownNode          ErrorCode = "unknown_node"
	CodeConflictUnresolved   ErrorCode = "conflict_unresolved"
	CodeWriteRequiresPrimary ErrorCode = "write_requires_primary"
	CodeInUse                ErrorCode = "in_use"
	CodeVersionMismatch      ErrorCode = "version_mismatch"
	CodeTooLarge             ErrorCode = "too_large"
	CodeRateLimited          ErrorCode = "rate_limited"
	CodeNoPrimary            ErrorCode = "no_primary"
	CodeNodeUnreachable      ErrorCode = "node_unreachable"
	CodeHalted               ErrorCode = "halted"
)

// PROPOSED: these codes are not in RFC 0008. A maintainer has to accept them there before the first release.
const (
	CodeMethodNotAllowed     ErrorCode = "method_not_allowed"
	CodeUnsupportedMediaType ErrorCode = "unsupported_media_type"
	CodeInternalError        ErrorCode = "internal_error"
)

// ErrorEnvelope is the answer to a request that failed.
type ErrorEnvelope struct {
	Cluster ClusterInfo `json:"c"`
	Error   ErrorBody   `json:"error"`
}

// ErrorBody says what went wrong.
type ErrorBody struct {
	Code        ErrorCode `json:"code"`
	Message     string    `json:"message"`
	IsRetryable bool      `json:"retryable"`
	Details     any       `json:"details"`
}

// Problem is one value that is not valid.
type Problem struct {
	Field   string `json:"field"` // Its path in the body, such as "answers[0].ttl".
	Message string `json:"message"`
}

// ValidationDetails are the details of [CodeValidationFailed].
type ValidationDetails struct {
	Problems []Problem `json:"problems"`
}

// Dependent is an item that depends on another.
type Dependent struct {
	Kind string `json:"kind"` // Such as "zone".
	ID   string `json:"id"`   // As in the path of the item.
}

// InUseDetails are the details of [CodeInUse].
type InUseDetails struct {
	UsedBy []Dependent `json:"used_by"`
}
