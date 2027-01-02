package resolver

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"codeberg.org/miekg/dns"
	"github.com/VictoriaMetrics/metrics"
)

func TestForwardLogsOutagesOnce(t *testing.T) {
	good := startServer(t).provider.NextServer()
	var logged bytes.Buffer
	isDown := false
	u := NewUpstream(
		WithProvider(&StaticProvider{servers: []UpstreamResolver{good}}),
		WithMetrics(metrics.NewSet()),
		WithLogger(slog.New(slog.NewTextHandler(&logged, nil))),
		WithExchangePolicy(func(send func(string) (*dns.Msg, error)) (*dns.Msg, error) {
			if isDown {
				return nil, errors.New("timeout")
			}
			return send("udp")
		}),
	)
	forward := func(ctx context.Context, times, wantLines int) {
		t.Helper()
		for range times {
			_, _ = u.Forward(ctx, dns.NewMsg("both.example.com", dns.TypeA))
		}
		if got := strings.Count(logged.String(), "\n"); got != wantLines {
			t.Errorf("%d lines, want %d:\n%s", got, wantLines, &logged)
		}
	}

	forward(t.Context(), 3, 0)
	isDown = true
	forward(t.Context(), 1, 0) // Two attempts, which may be bad luck.
	isDown = false
	forward(t.Context(), 1, 0)
	isDown = true
	forward(t.Context(), 10, 1)
	isDown = false
	forward(t.Context(), 10, 2)
	if got := logged.String(); !strings.Contains(got, "does not answer") || !strings.Contains(got, "answers again") {
		t.Errorf("log = %s", got)
	}
	if strings.Contains(logged.String(), "example.com") {
		t.Errorf("the log has the name that was asked for: %s", &logged)
	}
}

func TestForwardDoesNotBlameTheServerWhenTheCallerGivesUp(t *testing.T) {
	var logged bytes.Buffer
	var giveUp context.CancelFunc
	u := NewUpstream(
		WithLogger(slog.New(slog.NewTextHandler(&logged, nil))),
		WithExchangePolicy(func(func(string) (*dns.Msg, error)) (*dns.Msg, error) {
			giveUp()
			return nil, context.Canceled
		}),
	)
	for range 4 * failuresUntilDown { // The default provider has two servers.
		ctx, cancel := context.WithCancel(t.Context())
		giveUp = cancel
		_, _ = u.Forward(ctx, dns.NewMsg("example.com", dns.TypeA))
		cancel()
	}
	if logged.Len() > 0 {
		t.Errorf("log = %s", &logged)
	}
}
