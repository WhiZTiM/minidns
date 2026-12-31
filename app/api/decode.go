package api

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/WhiZTiM/minidns/app/api/models"
)

// DecodeBody reads the JSON body of a request. It refuses fields that T does not have and names that appear twice, so
// that a misspelt field is not silently ignored. The size is limited before it, see [WithMaxBodySize].
//
// It does not check whether a field is missing. Use a pointer where that differs from the zero value.
func DecodeBody[T any](req *http.Request) (T, error) {
	var value T
	if err := checkContentType(req.Header); err != nil {
		return value, err
	}
	body, err := io.ReadAll(req.Body)
	if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return value, newTooLargeError(tooLarge.Limit)
	}
	if err != nil {
		return value, NewInvalidRequestError("The body could not be read to its end.")
	}

	switch trimmed := strings.Trim(string(body), " \t\r\n"); trimmed {
	case "":
		return value, NewInvalidRequestError("The body is empty. This request needs one in JSON.")
	case "null":
		return value, NewInvalidRequestError("The body is null. This request needs a value.")
	}
	if err := json.Unmarshal(body, &value, json.RejectUnknownMembers(true)); err != nil {
		var empty T
		return empty, describeJSONError(err)
	}
	return value, nil
}

func checkContentType(header http.Header) error {
	value, isPresent, err := readSingleHeader(header, "Content-Type")
	if err != nil {
		return err
	}
	mediaType, params, err := mime.ParseMediaType(value)
	charset := params["charset"]
	if !isPresent || err != nil || mediaType != "application/json" || charset != "" && !strings.EqualFold(charset, "utf-8") {
		return NewError(models.CodeUnsupportedMediaType, "Content-Type must be application/json.")
	}
	return nil
}

func newTooLargeError(limit int64) *Error {
	return NewError(models.CodeTooLarge, "The body is larger than %d bytes, which is the limit.", limit)
}

// describeJSONError says where the fault is, but does not repeat the text of err, which names Go types.
func describeJSONError(err error) *Error {
	if syntactic, ok := errors.AsType[*jsontext.SyntacticError](err); ok {
		if errors.Is(err, jsontext.ErrDuplicateName) {
			return NewInvalidRequestError("The body has the field %s twice.", toFieldPath(syntactic.JSONPointer))
		}
		return NewInvalidRequestError("The body is not valid JSON at byte %d.", syntactic.ByteOffset)
	}
	if semantic, ok := errors.AsType[*json.SemanticError](err); ok {
		field := toFieldPath(semantic.JSONPointer)
		switch {
		case errors.Is(err, json.ErrUnknownName):
			return NewInvalidRequestError("The body has a field that is not known here: %s.", field)
		case field == "":
			return NewInvalidRequestError("The body has the wrong type of value.")
		default:
			return NewInvalidRequestError("The field %s has a value of the wrong type or out of range.", field)
		}
	}
	return NewInvalidRequestError("The body is not valid.")
}

// maxFieldPath bounds what is repeated from the body.
const maxFieldPath = 100

// toFieldPath turns "/answers/0/ttl" into "answers[0].ttl", the form that [models.Problem] uses.
func toFieldPath(pointer jsontext.Pointer) string {
	var path strings.Builder
	for token := range pointer.Tokens() {
		switch {
		case isAllDigits(token):
			path.WriteString("[" + token + "]")
		case path.Len() > 0:
			path.WriteString("." + token)
		default:
			path.WriteString(token)
		}
		if path.Len() > maxFieldPath {
			return strings.ToValidUTF8(path.String()[:maxFieldPath], "") + "..."
		}
	}
	return path.String()
}
