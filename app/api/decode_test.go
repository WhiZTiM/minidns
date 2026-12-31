package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/WhiZTiM/minidns/app/api/models"
)

type testBody struct {
	Name    string `json:"name"`
	Answers []struct {
		TTL uint32 `json:"ttl"`
	} `json:"answers"`
}

func newDecodeRoute(got *testBody) Route {
	return Route{
		Method: "POST", Path: "/a", IsPublic: true, IsWrite: true,
		Handler: func(w http.ResponseWriter, req *http.Request) (err error) {
			if *got, err = DecodeBody[testBody](req); err != nil {
				return err
			}
			return WriteData(w, req, "ok")
		},
	}
}

func TestDecodeBody(t *testing.T) {
	const jsonType = "application/json"
	for name, tt := range map[string]struct {
		contentType, body string
		status            int
		code              models.ErrorCode
		message           string // Part of it.
	}{
		"valid":            {jsonType, `{"name":"a","answers":[{"ttl":5}]}`, 200, "", ""},
		"charset":          {"application/json; charset=UTF-8", ` {"name":"a"} ` + "\n", 200, "", ""},
		"no type":          {"", `{}`, 415, models.CodeUnsupportedMediaType, "Content-Type"},
		"form":             {"application/x-www-form-urlencoded", `{}`, 415, models.CodeUnsupportedMediaType, "Content-Type"},
		"plain text":       {"text/plain", `{}`, 415, models.CodeUnsupportedMediaType, "Content-Type"},
		"other charset":    {"application/json; charset=latin1", `{}`, 415, models.CodeUnsupportedMediaType, "Content-Type"},
		"malformed type":   {"application/json; charset", `{}`, 415, models.CodeUnsupportedMediaType, "Content-Type"},
		"empty":            {jsonType, "", 400, models.CodeInvalidRequest, "empty"},
		"only space":       {jsonType, " \n\t", 400, models.CodeInvalidRequest, "empty"},
		"null":             {jsonType, " null ", 400, models.CodeInvalidRequest, "null"},
		"list":             {jsonType, "[]", 400, models.CodeInvalidRequest, "wrong type"},
		"unknown field":    {jsonType, `{"nmae":"a"}`, 400, models.CodeInvalidRequest, "not known here: nmae."},
		"other case":       {jsonType, `{"Name":"a"}`, 400, models.CodeInvalidRequest, "not known here: Name."},
		"nested unknown":   {jsonType, `{"answers":[{},{"tttl":1}]}`, 400, models.CodeInvalidRequest, "answers[1].tttl"},
		"wrong type":       {jsonType, `{"answers":[{"ttl":"x"}]}`, 400, models.CodeInvalidRequest, "answers[0].ttl"},
		"out of range":     {jsonType, `{"answers":[{"ttl":-1}]}`, 400, models.CodeInvalidRequest, "answers[0].ttl"},
		"twice":            {jsonType, `{"name":"a","name":"b"}`, 400, models.CodeInvalidRequest, "name twice"},
		"trailing data":    {jsonType, `{"name":"a"} {}`, 400, models.CodeInvalidRequest, "not valid JSON at byte 13"},
		"cut off":          {jsonType, `{"name":"a`, 400, models.CodeInvalidRequest, "not valid JSON"},
		"control":          {jsonType, "{\"name\":\"a\x00\"}", 400, models.CodeInvalidRequest, "not valid JSON"},
		"invalid UTF-8":    {jsonType, "{\"name\":\"\xff\"}", 400, models.CodeInvalidRequest, "not valid JSON"},
		"deep":             {jsonType, strings.Repeat("[", 15000), 400, models.CodeInvalidRequest, ""},
		"deep and unknown": {jsonType, `{"name":` + strings.Repeat(`{"a":`, 3000), 400, models.CodeInvalidRequest, ""},
		"long name":        {jsonType, `{"` + strings.Repeat("é", 10000) + `":1}`, 400, models.CodeInvalidRequest, "..."},
		"too large":        {jsonType, `{"name":"` + strings.Repeat("a", 20<<10) + `"}`, 413, models.CodeTooLarge, "20480 bytes"},
	} {
		for _, isLengthKnown := range []bool{true, false} {
			t.Run(name, func(t *testing.T) {
				var got testBody
				handler := newTestAPI(t, WithMaxBodySize(20<<10)).NewHandler([]Route{newDecodeRoute(&got)})
				req := newTestRequest("POST", "/a", tt.body)
				if tt.contentType != "" {
					req.Header.Set("Content-Type", tt.contentType)
				}
				if !isLengthKnown {
					req.ContentLength = -1
				}
				recorder := send(handler, req)
				if tt.code == "" {
					if recorder.Code != tt.status || got.Name != "a" {
						t.Errorf("status %d, decoded %+v", recorder.Code, got)
					}
					return
				}
				message := checkError(t, recorder, tt.status, tt.code)
				if !strings.Contains(message, tt.message) {
					t.Errorf("no %q in %q", tt.message, message)
				}
				if len(message) > 300 || strings.Contains(message, "testBody") {
					t.Errorf("message = %q", message)
				}
				if got.Name != "" {
					t.Errorf("a refused body left %+v", got)
				}
			})
		}
	}
}

func TestMaxBodySize(t *testing.T) {
	var got testBody
	route := newDecodeRoute(&got)
	for _, tt := range []struct {
		routeLimit int64
		size       int
		status     int
	}{
		{0, DefaultMaxBodySize, 200},
		{0, DefaultMaxBodySize + 1, 413},
		{100, 100, 200},
		{100, 101, 413},
		{DefaultMaxBodySize + 1, DefaultMaxBodySize + 1, 200},
	} {
		route.MaxBodySize = tt.routeLimit
		body := `{"name":"` + strings.Repeat("a", tt.size-11) + `"}`
		recorder := send(newTestAPI(t).NewHandler([]Route{route}), newTestRequest("POST", "/a", body, "Content-Type: application/json"))
		if recorder.Code != tt.status {
			t.Errorf("limit %d, size %d: status = %d, want %d", tt.routeLimit, len(body), recorder.Code, tt.status)
		}
	}
}

// Whatever the body is, the error is one that the client may see, and what is accepted is valid JSON.
func FuzzDecodeBody(f *testing.F) {
	for _, seed := range []string{
		`{"name":"a","answers":[{"ttl":5}]}`, `{"name":"a"}{}`, `null`, `[[[[`, `{"a":{"b":1}}`, "{\"\xff\":1}", `{"name":1e999}`, ``,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, body string) {
		req := httptest.NewRequest("POST", "/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		_, err := DecodeBody[testBody](req)
		if err == nil {
			if !json.Valid([]byte(body)) {
				t.Errorf("%q was accepted", body)
			}
			return
		}
		if apiErr, ok := errors.AsType[*Error](err); !ok || apiErr.Code != models.CodeInvalidRequest || len(apiErr.Message) > 300 {
			t.Errorf("error = %v", err)
		}
	})
}
