package blocklist

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// maxListSize is the largest list to accept, in bytes after decompression. Two million names in
	// hosts-file format take about half of it.
	maxListSize = 128 << 20
	// stallTimeout is how long to wait for the response to start, redirects included, and then for
	// each further piece of the list.
	stallTimeout = 30 * time.Second
	// downloadTimeout bounds the whole download, so that a server that sends a few bytes at a time
	// cannot occupy the downloader forever.
	downloadTimeout = 10 * time.Minute

	maxRedirects           = 5
	maxResponseHeaderBytes = 64 << 10
	downloadBufferSize     = 64 << 10
)

// Downloader downloads blocklists to files. Create one with [NewDownloader]. It is safe for concurrent
// use.
type Downloader struct {
	maxSize      int64
	stallTimeout time.Duration
	timeout      time.Duration
}

// NewDownloader returns a downloader with the default limits.
func NewDownloader() *Downloader {
	return &Downloader{
		maxSize:      maxListSize,
		stallTimeout: stallTimeout,
		timeout:      downloadTimeout,
	}
}

// Download streams the blocklist at rawURL, which must be http or https, to the file at path. A list
// compressed with gzip is stored decompressed.
//
// The list is written to a temporary file in the same directory, which replaces path only once it is
// complete. If Download fails, a file already at path is unchanged. Errors name the host but not the
// rest of the URL, which may hold credentials.
func (d *Downloader) Download(ctx context.Context, rawURL, path string) error {
	source, err := url.Parse(rawURL)
	if err != nil || source.Host == "" {
		// The parser's error quotes parts of the URL, so it is left out.
		return errors.New("download blocklist: invalid URL")
	}

	ctx, cancelTimeout := context.WithTimeoutCause(
		ctx,
		d.timeout,
		fmt.Errorf("not finished after %s", d.timeout),
	)
	defer cancelTimeout()

	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	watchdog := time.AfterFunc(d.stallTimeout, func() {
		cancel(fmt.Errorf("server sent no data for %s", d.stallTimeout))
	})
	defer watchdog.Stop()

	if err := d.saveList(ctx, watchdog, source, path); err != nil {
		if ctx.Err() != nil {
			err = context.Cause(ctx) // Says which limit was reached, or that the caller cancelled.
		}
		return fmt.Errorf("download blocklist from %s: %w", source.Host, err)
	}
	return nil
}

// saveList requests source and stores the response at path. The watchdog is running when saveList is
// called, and must run only while saveList waits for the server.
func (d *Downloader) saveList(ctx context.Context, watchdog *time.Timer, source *url.URL, path string) error {
	resp, err := httpGet(ctx, source)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server replied with status %d", resp.StatusCode)
	}
	// The HTTP client has already handled gzip, and removed the header.
	if encoding := resp.Header.Get("Content-Encoding"); encoding != "" && encoding != "identity" {
		return fmt.Errorf("server used unsupported content encoding %q", encoding)
	}
	errTooLarge := fmt.Errorf("list is larger than %d bytes", d.maxSize)
	if resp.ContentLength > d.maxSize {
		return errTooLarge
	}
	body, err := decompressIfGzip(resp.Body)
	if err != nil {
		return describeReadError(err)
	}
	watchdog.Stop()

	file, err := os.CreateTemp(filepath.Dir(path), ".blocklist-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) // Fails harmlessly once the file has been renamed.
	defer file.Close()

	// io.CopyBuffer would ignore the buffer, because os.File implements io.ReaderFrom.
	buf := make([]byte, downloadBufferSize)
	var size int64
	for {
		watchdog.Reset(d.stallTimeout)
		n, readErr := body.Read(buf)
		watchdog.Stop()

		size += int64(n)
		if size > d.maxSize {
			return errTooLarge
		}
		if _, err := file.Write(buf[:n]); err != nil {
			return err
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return describeReadError(readErr)
		}
	}
	if size == 0 {
		return errors.New("list is empty")
	}

	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// httpGet requests source, and removes URLs from the error if that fails.
func httpGet(ctx context.Context, source *url.URL) (*http.Response, error) {
	if !isHTTP(source) {
		return nil, errors.New("URL must be http or https")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.String(), nil)
	if err != nil {
		return nil, errors.New("invalid URL")
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxResponseHeaderBytes = maxResponseHeaderBytes
	transport.DisableKeepAlives = true // Lists are fetched rarely, so don't hold connections open.
	client := &http.Client{
		Transport:     transport,
		CheckRedirect: checkRedirect,
	}
	resp, err := client.Do(req)
	if urlErr, ok := errors.AsType[*url.Error](err); ok {
		err = urlErr.Err
		if strings.HasPrefix(err.Error(), "failed to parse Location header") {
			err = errors.New("redirected to an invalid URL")
		}
	}
	return resp, err
}

func checkRedirect(req *http.Request, via []*http.Request) error {
	req.Header.Del("Referer") // It would give any token in the previous URL to the next server.
	switch {
	case len(via) > maxRedirects:
		return fmt.Errorf("more than %d redirects", maxRedirects)
	case !isHTTP(req.URL):
		return errors.New("redirected to a URL that is not http or https")
	case via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme == "http":
		return errors.New("redirected from https to http")
	}
	return nil
}

func isHTTP(u *url.URL) bool {
	return u.Scheme == "http" || u.Scheme == "https"
}

// decompressIfGzip returns body, decompressed if it is a gzip file. It looks at the content because the
// name in the URL and the headers are not reliable signs of a .gz file.
func decompressIfGzip(body io.Reader) (io.Reader, error) {
	buffered := bufio.NewReader(body)
	magic, err := buffered.Peek(2)
	if err != nil && err != io.EOF {
		return nil, err
	}
	if !bytes.Equal(magic, []byte{0x1f, 0x8b}) {
		return buffered, nil
	}
	return gzip.NewReader(buffered)
}

func describeReadError(err error) error {
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("list is truncated: %w", err)
	}
	return fmt.Errorf("read list: %w", err)
}
