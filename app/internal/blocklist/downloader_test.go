package blocklist

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const (
	testList = "0.0.0.0 ads.example.com\n0.0.0.0 tracker.example.com\n"
	oldList  = "0.0.0.0 old.example.com\n"
)

// testLimits are low enough to reach quickly, but not by accident on a slow machine.
var testLimits = Downloader{
	maxSize:      1 << 20,
	stallTimeout: 10 * time.Second,
	timeout:      time.Minute,
}

func gzipped(t *testing.T, content []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// checkDir fails the test unless the directory of path holds only path, with the given content.
func checkDir(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("file holds %d bytes starting %.40q, want %d bytes starting %.40q", len(got), got, len(want), want)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("directory holds %v, want only the list", entries)
	}
}

func TestDownload(t *testing.T) {
	compressed := gzipped(t, []byte(testList))
	mux := http.NewServeMux()
	mux.HandleFunc("/plain", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, testList)
	})
	mux.HandleFunc("/encoded", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Write(compressed)
	})
	mux.HandleFunc("/list.gz", func(w http.ResponseWriter, r *http.Request) {
		w.Write(compressed)
	})
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/target", http.StatusFound)
	})
	mux.HandleFunc("/target", func(w http.ResponseWriter, r *http.Request) {
		if referer := r.Header.Get("Referer"); referer != "" {
			t.Errorf("redirect sent Referer %q", referer)
		}
		io.WriteString(w, testList)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	for _, route := range []string{"/plain", "/encoded", "/list.gz", "/redirect?token=secret"} {
		t.Run(route, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "list.txt")
			// The second download replaces the first.
			for range 2 {
				if err := NewDownloader().Download(t.Context(), server.URL+route, path); err != nil {
					t.Fatal(err)
				}
				checkDir(t, path, testList)
			}
		})
	}
}

func TestDownloadFailureKeepsExistingFile(t *testing.T) {
	oversized := bytes.Repeat([]byte("a"), int(testLimits.maxSize)+1)
	oversizedGzip := gzipped(t, oversized)

	tests := []struct {
		name    string
		limits  func(*Downloader)
		handler http.HandlerFunc
		wantErr string
	}{
		{
			name: "not found",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.NotFound(w, r)
			},
			wantErr: "status 404",
		},
		{
			name:    "empty",
			handler: func(w http.ResponseWriter, r *http.Request) {},
			wantErr: "list is empty",
		},
		{
			name: "truncated with Content-Length",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "1000")
				io.WriteString(w, testList)
			},
			wantErr: "list is truncated",
		},
		{
			name: "truncated without Content-Length",
			handler: func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, testList)
				w.(http.Flusher).Flush()
				panic(http.ErrAbortHandler)
			},
			wantErr: "list is truncated",
		},
		{
			name: "truncated gzip file",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Write(oversizedGzip[:len(oversizedGzip)/2])
			},
			wantErr: "list is truncated",
		},
		{
			name: "too large with Content-Length",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Length", "1048577")
				w.Write(oversized)
			},
			wantErr: "larger than 1048576 bytes",
		},
		{
			name: "too large without Content-Length",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.(http.Flusher).Flush()
				w.Write(oversized)
			},
			wantErr: "larger than 1048576 bytes",
		},
		{
			name: "gzip encoding expands past the limit",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Encoding", "gzip")
				w.Write(oversizedGzip)
			},
			wantErr: "larger than 1048576 bytes",
		},
		{
			name: "gzip file expands past the limit",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Write(oversizedGzip)
			},
			wantErr: "larger than 1048576 bytes",
		},
		{
			name: "unsupported encoding",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Encoding", "br")
				io.WriteString(w, testList)
			},
			wantErr: `unsupported content encoding "br"`,
		},
		{
			name:   "no response",
			limits: func(d *Downloader) { d.stallTimeout = 50 * time.Millisecond },
			handler: func(w http.ResponseWriter, r *http.Request) {
				<-r.Context().Done()
			},
			wantErr: "no data for 50ms",
		},
		{
			name:   "stalled body",
			limits: func(d *Downloader) { d.stallTimeout = 50 * time.Millisecond },
			handler: func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, testList)
				w.(http.Flusher).Flush()
				<-r.Context().Done()
			},
			wantErr: "no data for 50ms",
		},
		{
			name:   "gzip that never yields data",
			limits: func(d *Downloader) { d.stallTimeout = 50 * time.Millisecond },
			handler: func(w http.ResponseWriter, r *http.Request) {
				empty := gzipped(t, nil)
				for r.Context().Err() == nil {
					w.Write(empty)
				}
			},
			wantErr: "no data for 50ms",
		},
		{
			name:   "total time",
			limits: func(d *Downloader) { d.timeout = 100 * time.Millisecond },
			handler: func(w http.ResponseWriter, r *http.Request) {
				for r.Context().Err() == nil {
					io.WriteString(w, "a")
					w.(http.Flusher).Flush()
					time.Sleep(time.Millisecond)
				}
			},
			wantErr: "not finished after 100ms",
		},
		{
			name: "redirect to another scheme",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "file:///etc/passwd?token=secret")
				w.WriteHeader(http.StatusFound)
			},
			wantErr: "redirected to a URL that is not http or https",
		},
		{
			name: "redirect to an invalid URL",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Location", "https://example.com/%zz?token=secret")
				w.WriteHeader(http.StatusFound)
			},
			wantErr: "redirected to an invalid URL",
		},
		{
			name: "redirect loop",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, r.URL.String(), http.StatusFound)
			},
			wantErr: "more than 5 redirects",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(test.handler)
			defer server.Close()
			path := filepath.Join(t.TempDir(), "list.txt")
			if err := os.WriteFile(path, []byte(oldList), 0o600); err != nil {
				t.Fatal(err)
			}
			limits := testLimits
			if test.limits != nil {
				test.limits(&limits)
			}

			source := strings.Replace(server.URL, "://", "://user:secret@", 1) + "/list?token=secret"
			err := limits.Download(t.Context(), source, path)
			if err == nil || !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("got error %v, want one containing %q", err, test.wantErr)
			}
			if err != nil && strings.Contains(err.Error(), "secret") {
				t.Errorf("error leaks a secret: %v", err)
			}
			checkDir(t, path, oldList)
		})
	}
}

func TestDownloadRefusesRedirectFromHTTPS(t *testing.T) {
	previous := httptest.NewRequest(http.MethodGet, "https://example.com/list", nil)
	next := httptest.NewRequest(http.MethodGet, "http://example.com/list", nil)
	if err := checkRedirect(next, []*http.Request{previous}); err == nil {
		t.Error("redirect from https to http was allowed")
	}
}

func TestDownloadCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, testList)
		w.(http.Flusher).Flush()
		cancel()
		<-r.Context().Done()
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "list.txt")
	if err := os.WriteFile(path, []byte(oldList), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := NewDownloader().Download(ctx, server.URL, path); !errors.Is(err, context.Canceled) {
		t.Errorf("got error %v, want context.Canceled", err)
	}
	checkDir(t, path, oldList)
}

func TestDownloadBadURL(t *testing.T) {
	refused := httptest.NewServer(http.NotFoundHandler())
	refused.Close() // Nothing listens on its address any more.

	for _, source := range []string{
		"",
		"user:secret@example.com/list",
		"ftp://user:secret@example.com/list?token=secret",
		"file:///secret",
		"https://user:secret/list@example.com",
		"https://example.com/%zz?token=secret",
		strings.Replace(refused.URL, "://", "://user:secret@", 1) + "/secret?token=secret",
	} {
		dir := t.TempDir()
		err := NewDownloader().Download(t.Context(), source, filepath.Join(dir, "list.txt"))
		if err == nil {
			t.Errorf("%q: got no error", source)
			continue
		}
		if strings.Contains(err.Error(), "secret") {
			t.Errorf("%q: error leaks a secret: %v", source, err)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("%q: directory holds %v, want nothing", source, entries)
		}
	}
}

func TestDownloadSlowButProgressing(t *testing.T) {
	const chunks = 8
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for range chunks {
			io.WriteString(w, testList)
			w.(http.Flusher).Flush()
			time.Sleep(100 * time.Millisecond)
		}
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "list.txt")

	limits := testLimits
	limits.stallTimeout = 600 * time.Millisecond // Less than the whole download takes.
	if err := limits.Download(t.Context(), server.URL, path); err != nil {
		t.Fatal(err)
	}
	checkDir(t, path, strings.Repeat(testList, chunks))
}

// downloadAllocs returns the bytes allocated, by client and server together, for a list of size bytes.
func downloadAllocs(t *testing.T, size int) uint64 {
	t.Helper()
	chunk := bytes.Repeat([]byte("a"), 64<<10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for range size / len(chunk) {
			w.Write(chunk)
		}
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "list.txt")

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if err := NewDownloader().Download(t.Context(), server.URL, path); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)

	if info, err := os.Stat(path); err != nil || info.Size() != int64(size) {
		t.Fatalf("got file %v, error %v, want %d bytes", info, err, size)
	}
	return after.TotalAlloc - before.TotalAlloc
}

func TestDownloadMemoryDoesNotGrowWithSize(t *testing.T) {
	small := downloadAllocs(t, 1<<20)
	large := downloadAllocs(t, 32<<20)
	t.Logf("allocated %d KB for 1 MB, %d KB for 32 MB", small>>10, large>>10)
	if large > small+1<<20 {
		t.Errorf("allocated %d bytes for 32 MB, against %d for 1 MB", large, small)
	}
}
