package dnsserver

import (
	"bytes"
	"strings"
	"testing"

	"codeberg.org/miekg/dns"
	"github.com/VictoriaMetrics/metrics"

	"github.com/WhiZTiM/minidns/app/internal/ratelimiter"
)

func TestDNSServiceMetrics(t *testing.T) {
	limiter, err := ratelimiter.NewClientRateLimiter(1, 3)
	if err != nil {
		t.Fatal(err)
	}
	set := metrics.NewSet()
	// The service stops before the metrics are read, so that every query has been counted.
	t.Run("queries", func(t *testing.T) {
		addr := startService(
			t,
			"127.0.0.1:0",
			startFakeUpstream(t),
			WithClientRateLimiter(limiter),
			WithMetrics(set),
		)
		for _, query := range [][2]string{
			{"small.example.com", "udp"},
			{"small.example.com", "tcp"},
			{"missing.example.com", "udp"},
			{"small.example.com", "udp"}, // Over the limit.
		} {
			if _, err := dns.Exchange(t.Context(), dns.NewMsg(query[0], dns.TypeA), query[1], addr); err != nil {
				t.Fatal(err)
			}
		}
	})

	var output bytes.Buffer
	set.WritePrometheus(&output)
	for _, want := range []string{
		`minidns_dns_queries_total{protocol="udp"} 3`,
		`minidns_dns_queries_total{protocol="tcp"} 1`,
		`minidns_dns_replies_total{rcode="NOERROR"} 2`,
		`minidns_dns_replies_total{rcode="NXDOMAIN"} 1`,
		`minidns_dns_replies_total{rcode="REFUSED"} 1`,
		`minidns_dns_refused_total{reason="rate_limit"} 1`,
		`minidns_dns_refused_total{reason="not_local"} 0`,
		`minidns_dns_query_duration_seconds_count 4`,
	} {
		if !strings.Contains(output.String(), want+"\n") {
			t.Errorf("no %q in:\n%s", want, output.String())
		}
	}
	if strings.Contains(output.String(), "example") || strings.Contains(output.String(), "127.0.0.1") {
		t.Errorf("a name or client address in:\n%s", output.String())
	}
}
