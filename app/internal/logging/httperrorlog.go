package logging

import (
	"bytes"
	"context"
	"log"
	"log/slog"
)

// NewHTTPErrorLog returns what an [net/http.Server] needs as its ErrorLog to log to logger. Failed TLS handshakes are
// only logged for debugging: they hold the client's address, and a browser or node that does not trust a certificate
// causes one every few seconds.
func NewHTTPErrorLog(logger *slog.Logger) *log.Logger {
	return log.New(&httpErrorWriter{logger}, "", 0)
}

type httpErrorWriter struct {
	logger *slog.Logger
}

func (w *httpErrorWriter) Write(message []byte) (int, error) {
	level := slog.LevelWarn
	if bytes.Contains(message, []byte("TLS handshake error")) {
		level = slog.LevelDebug
	}
	w.logger.Log(context.Background(), level, string(bytes.TrimSpace(message)))
	return len(message), nil
}
