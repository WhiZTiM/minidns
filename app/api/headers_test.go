package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/WhiZTiM/minidns/app/api/models"
)

func TestParseHeaders(t *testing.T) {
	read := &Route{}
	write := &Route{IsWrite: true, NeedsIdempotencyKey: true, TakesIfMatch: true}
	const key = "Idempotency-Key: 5f0c-1"
	for name, tt := range map[string]struct {
		route   *Route
		headers []string
		code    models.ErrorCode // Empty if they are accepted.
		names   string           // The header that the message has to name.
	}{
		"none":                    {read, nil, "", ""},
		"primary":                 {read, []string{"X-Host: primary"}, "", ""},
		"self":                    {read, []string{"X-Host: self"}, "", ""},
		"node name":               {read, []string{"X-Host: pi-2.example.com"}, "", ""},
		"node ID":                 {read, []string{"X-Host: " + strings.Repeat("ab", 32)}, "", ""},
		"empty node":              {read, []string{"X-Host: "}, models.CodeInvalidRequest, "X-Host"},
		"reserved in capitals":    {read, []string{"X-Host: SELF"}, models.CodeInvalidRequest, "X-Host"},
		"node with a space":       {read, []string{"X-Host: a b"}, models.CodeInvalidRequest, "X-Host"},
		"node with a line break":  {read, []string{"X-Host: a\r\nb"}, models.CodeInvalidRequest, "X-Host"},
		"node not in ASCII":       {read, []string{"X-Host: pí"}, models.CodeInvalidRequest, "X-Host"},
		"node too long":           {read, []string{"X-Host: " + strings.Repeat("a", 254)}, models.CodeInvalidRequest, "X-Host"},
		"two nodes":               {read, []string{"X-Host: a", "X-Host: b"}, models.CodeInvalidRequest, "X-Host"},
		"key":                     {write, []string{key}, "", ""},
		"UUID as key":             {write, []string{"Idempotency-Key: 123e4567-e89b-12d3-a456-426614174000"}, "", ""},
		"longest key":             {write, []string{"Idempotency-Key: " + strings.Repeat("a", 128)}, "", ""},
		"no key":                  {write, nil, models.CodeInvalidRequest, "Idempotency-Key"},
		"empty key":               {write, []string{"Idempotency-Key: "}, models.CodeInvalidRequest, "Idempotency-Key"},
		"key too long":            {write, []string{"Idempotency-Key: " + strings.Repeat("a", 129)}, models.CodeInvalidRequest, "Idempotency-Key"},
		"key with a NUL":          {write, []string{"Idempotency-Key: a\x00"}, models.CodeInvalidRequest, "Idempotency-Key"},
		"wrong key on a read":     {read, []string{"Idempotency-Key: a b"}, models.CodeInvalidRequest, "Idempotency-Key"},
		"two keys":                {write, []string{key, key}, models.CodeInvalidRequest, "Idempotency-Key"},
		"If-Match":                {write, []string{key, `If-Match: "v12"`}, "", ""},
		"If-Match not supported":  {&Route{IsWrite: true}, []string{`If-Match: "v12"`}, models.CodeInvalidRequest, "If-Match"},
		"If-Match without quotes": {write, []string{key, `If-Match: v12`}, models.CodeInvalidRequest, "If-Match"},
		"token":                   {read, []string{"Authorization: bearer abc-._~+/9=="}, "", ""},
		"other scheme":            {read, []string{"Authorization: Basic YTpi"}, models.CodeUnauthenticated, "Authorization"},
		"no token":                {read, []string{"Authorization: Bearer "}, models.CodeUnauthenticated, "Authorization"},
		"only padding":            {read, []string{"Authorization: Bearer =="}, models.CodeUnauthenticated, "Authorization"},
		"empty":                   {read, []string{"Authorization: "}, models.CodeUnauthenticated, "Authorization"},
		"token with a space":      {read, []string{"Authorization: Bearer a b"}, models.CodeUnauthenticated, "Authorization"},
		"token too long":          {read, []string{"Authorization: Bearer " + strings.Repeat("a", 513)}, models.CodeUnauthenticated, "Authorization"},
		"two tokens":              {read, []string{"Authorization: Bearer a", "Authorization: Bearer b"}, models.CodeInvalidRequest, "Authorization"},
		"CSRF token":              {read, []string{"X-CSRF-Token: abc"}, "", ""},
		"empty CSRF token":        {read, []string{"X-CSRF-Token: "}, models.CodeInvalidRequest, "X-CSRF-Token"},
		"CSRF token with a quote": {read, []string{`X-CSRF-Token: a"b`}, models.CodeInvalidRequest, "X-CSRF-Token"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parseHeaders(newTestRequest("GET", "/", "", tt.headers...).Header, tt.route)
			if tt.code == "" {
				if err != nil {
					t.Error(err)
				}
				return
			}
			apiErr, _ := err.(*Error)
			if apiErr == nil || apiErr.Code != tt.code || !strings.Contains(apiErr.Message, tt.names) {
				t.Errorf("error = %v, want %s that names %s", err, tt.code, tt.names)
			}
		})
	}
}

func TestParsedHeaders(t *testing.T) {
	req := newTestRequest("GET", "/", "", "X-Host: node-b", "Idempotency-Key: k1", "Authorization: Bearer t1", "X-CSRF-Token: c1", `If-Match: "1"`)
	got, err := parseHeaders(req.Header, &Route{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Host != "node-b" || got.IdempotencyKey != "k1" || got.BearerToken != "t1" || got.CSRFToken != "c1" || !got.IfMatch.Matches(`"1"`) {
		t.Errorf("headers = %+v", got)
	}
}

func TestIfMatch(t *testing.T) {
	for _, tt := range []struct {
		values   []string
		isValid  bool
		matching string // The versions that match, of 1, 2 and 3.
	}{
		{nil, true, "123"},
		{[]string{"*"}, true, "123"},
		{[]string{`"1"`}, true, "1"},
		{[]string{" \"1\" ,\"3\"\t"}, true, "13"},
		{[]string{`"1"`, `"2"`}, true, "12"},
		{[]string{`W/"1"`}, true, ""},
		{[]string{`W/"1", "2"`}, true, "2"},
		{[]string{`"1,2"`}, true, ""},
		{[]string{`""`}, true, ""},
		{[]string{""}, false, ""},
		{[]string{`1`}, false, ""},
		{[]string{`"1`}, false, ""},
		{[]string{`w/"1"`}, false, ""},
		{[]string{`W/`}, false, ""},
		{[]string{`"1" "2"`}, false, ""},
		{[]string{`"1",`}, false, ""},
		{[]string{`*, "1"`}, false, ""},
		{[]string{`"a b"`}, false, ""},
		{[]string{"\"\x00\""}, false, ""},
		{[]string{`"` + strings.Repeat("a", 1023) + `"`}, false, ""},
		{[]string{strings.Repeat(`"1",`, 16) + `"1"`}, false, ""},
	} {
		header := http.Header{"If-Match": tt.values}
		headers, err := parseHeaders(header, &Route{IsWrite: true, TakesIfMatch: true})
		if (err == nil) != tt.isValid {
			t.Errorf("%q: error = %v", tt.values, err)
			continue
		}
		if err != nil {
			continue
		}
		var matching string
		for _, version := range []string{"1", "2", "3"} {
			if headers.IfMatch.Matches(ETag(version)) {
				matching += version
			}
		}
		if matching != tt.matching {
			t.Errorf("%q matches %q, want %q", tt.values, matching, tt.matching)
		}
	}
}

func TestETagIsAlwaysValid(t *testing.T) {
	for _, version := range []string{"", "v12", `a"b`, "a b", "\x00\r\n", "é", "a,b"} {
		match, err := parseIfMatch([]string{ETag(version)})
		if err != nil || !match.Matches(ETag(version)) {
			t.Errorf("the ETag of %q is %s: %v", version, ETag(version), err)
		}
	}
	if ETag(`a"b`) == ETag("ab") {
		t.Error("two versions have the same ETag")
	}
}

func FuzzParseHeaders(f *testing.F) {
	f.Add("self", "5f0c-1", `W/"a", "b"`, "Bearer abc=", "abc")
	f.Add("", "\x00", `"`, "Bearer", "=")
	f.Add("a\r\nb", strings.Repeat("a", 1000), `"a",,`, "bearer  x", "é")
	f.Fuzz(func(t *testing.T, host, key, ifMatch, authorization, csrfToken string) {
		headers, err := parseHeaders(http.Header{
			"X-Host":          {host},
			"Idempotency-Key": {key},
			"If-Match":        {ifMatch},
			"Authorization":   {authorization},
			"X-Csrf-Token":    {csrfToken},
		}, &Route{IsWrite: true, NeedsIdempotencyKey: true, TakesIfMatch: true})
		if err != nil {
			if _, ok := err.(*Error); !ok {
				t.Errorf("error = %v", err)
			}
			return
		}
		for _, value := range []string{headers.Host, headers.IdempotencyKey, headers.BearerToken, headers.CSRFToken} {
			if value == "" || len(value) > maxTokenLength || strings.ContainsFunc(value, func(r rune) bool { return r <= ' ' || r > '~' }) {
				t.Errorf("%q was accepted", value)
			}
		}
		if !headers.IfMatch.IsPresent() {
			t.Error("If-Match was lost")
		}
	})
}
