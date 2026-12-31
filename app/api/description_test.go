package api

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/WhiZTiM/minidns/app/api/models"
)

func getDescription(method string, header http.Header) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api/v1/openapi.json", nil)
	req.Header = header
	recorder := httptest.NewRecorder()
	if err := NewDescriptionHandler()(recorder, req); err != nil {
		http.Error(recorder, err.Error(), http.StatusInternalServerError)
	}
	return recorder
}

func TestEmbeddedDescriptionIsUpToDate(t *testing.T) {
	want, err := os.ReadFile("openapi.gen.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := unpackDescription()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Error("openapi.gen.json.gz does not hold openapi.gen.json. Run `make api`")
	}
}

func TestDescriptionError(t *testing.T) {
	intact := descriptionGzip
	t.Cleanup(func() { descriptionGzip = intact })
	descriptionGzip = []byte("damaged")

	route := Route{Method: "GET", Path: "/openapi.json", Handler: NewDescriptionHandler(), IsPublic: true}
	recorder := send(newTestAPI(t).NewHandler([]Route{route}), newTestRequest("GET", "/openapi.json", ""))
	checkError(t, recorder, http.StatusInternalServerError, models.CodeInternalError)
}

func TestServeDescription(t *testing.T) {
	want, err := unpackDescription()
	if err != nil {
		t.Fatal(err)
	}

	packed := getDescription("GET", http.Header{"Accept-Encoding": {"gzip, deflate"}})
	if got := packed.Header().Get("Content-Encoding"); got != "gzip" {
		t.Errorf("content encoding = %q, want gzip", got)
	}
	reader, err := gzip.NewReader(packed.Body)
	if err != nil {
		t.Fatal(err)
	}
	unpacked, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(unpacked, want) {
		t.Error("the packed answer is not the description")
	}

	plain := getDescription("GET", http.Header{})
	if got := plain.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("content encoding = %q, want none", got)
	}
	if !bytes.Equal(plain.Body.Bytes(), want) || !json.Valid(want) {
		t.Error("the plain answer is not the description")
	}

	for _, recorder := range []*httptest.ResponseRecorder{packed, plain} {
		if recorder.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", recorder.Code)
		}
		if got := recorder.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("content type = %q", got)
		}
		if got := recorder.Header().Get("Vary"); got != "Accept-Encoding" {
			t.Errorf("vary = %q", got)
		}
	}
	if packed.Header().Get("ETag") == plain.Header().Get("ETag") {
		t.Error("the packed and the plain answer have the same ETag")
	}

	head := getDescription("HEAD", http.Header{})
	if head.Code != http.StatusOK || head.Body.Len() != 0 {
		t.Errorf("HEAD: status %d with %d bytes, want 200 without a body", head.Code, head.Body.Len())
	}
}

func TestServeDescriptionNotModified(t *testing.T) {
	for _, encoding := range []string{"gzip", "identity"} {
		first := getDescription("GET", http.Header{"Accept-Encoding": {encoding}})
		etag := first.Header().Get("ETag")
		for _, tt := range []struct {
			ifNoneMatch string
			status      int
		}{
			{etag, http.StatusNotModified},
			{`"other", W/` + etag, http.StatusNotModified},
			{"*", http.StatusNotModified},
			{`"other"`, http.StatusOK},
			{"not an etag", http.StatusOK},
		} {
			recorder := getDescription("GET", http.Header{"Accept-Encoding": {encoding}, "If-None-Match": {tt.ifNoneMatch}})
			if recorder.Code != tt.status {
				t.Errorf("%s, If-None-Match %s: status = %d, want %d", encoding, tt.ifNoneMatch, recorder.Code, tt.status)
			}
			if tt.status == http.StatusNotModified && (recorder.Body.Len() != 0 || recorder.Header().Get("ETag") != etag) {
				t.Errorf("%s, If-None-Match %s: %d bytes and ETag %q", encoding, tt.ifNoneMatch, recorder.Body.Len(),
					recorder.Header().Get("ETag"))
			}
		}
	}
}

func TestAcceptsGzip(t *testing.T) {
	for _, tt := range []struct {
		values []string
		want   bool
	}{
		{nil, false},
		{[]string{""}, false},
		{[]string{"gzip"}, true},
		{[]string{"br, GZIP ; q=0.5"}, true},
		{[]string{"br", "gzip"}, true},
		{[]string{"*"}, true},
		{[]string{"gzip;q=0"}, false},
		{[]string{"*, gzip;q=0.0"}, false},
		{[]string{"gzip, *;q=0"}, true},
		{[]string{"*;q=0"}, false},
		{[]string{"identity, br"}, false},
		{[]string{"gzip;q=high"}, false},
		{[]string{"gzip;q=NaN"}, false},
		{[]string{";;,=;q=,,"}, false},
	} {
		if got := acceptsGzip(tt.values); got != tt.want {
			t.Errorf("acceptsGzip(%q) = %v, want %v", tt.values, got, tt.want)
		}
	}
}
