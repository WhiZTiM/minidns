package dnsserver

import (
	"fmt"

	"codeberg.org/miekg/dns"
	"github.com/VictoriaMetrics/metrics"
)

// durationBuckets, in seconds, double from half a millisecond for a fast answer to 4 seconds for a query that
// failed on two upstreams.
var durationBuckets = metrics.ExponentialBuckets(0.0005, 2, 14)

// dnsMetrics has no labels with names or client addresses: they are private, and clients could use them to fill
// the memory.
type dnsMetrics struct {
	udpQueries     *metrics.Counter
	tcpQueries     *metrics.Counter
	replies        map[uint16]*metrics.Counter // By response code. Not changed after the start.
	otherReplies   *metrics.Counter
	refusedNetwork *metrics.Counter
	refusedRate    *metrics.Counter
	duration       *metrics.PrometheusHistogram
}

func newDNSMetrics(set *metrics.Set) *dnsMetrics {
	m := &dnsMetrics{
		udpQueries:     set.GetOrCreateCounter(`minidns_dns_queries_total{protocol="udp"}`),
		tcpQueries:     set.GetOrCreateCounter(`minidns_dns_queries_total{protocol="tcp"}`),
		replies:        make(map[uint16]*metrics.Counter),
		otherReplies:   set.GetOrCreateCounter(`minidns_dns_replies_total{rcode="other"}`),
		refusedNetwork: set.GetOrCreateCounter(`minidns_dns_refused_total{reason="not_local"}`),
		refusedRate:    set.GetOrCreateCounter(`minidns_dns_refused_total{reason="rate_limit"}`),
		duration:       set.GetOrCreatePrometheusHistogramExt("minidns_dns_query_duration_seconds", durationBuckets),
	}
	for _, rcode := range []uint16{
		dns.RcodeSuccess,
		dns.RcodeFormatError,
		dns.RcodeServerFailure,
		dns.RcodeNameError,
		dns.RcodeNotImplemented,
		dns.RcodeRefused,
	} {
		name := fmt.Sprintf(`minidns_dns_replies_total{rcode=%q}`, dns.RcodeToString[rcode])
		m.replies[rcode] = set.GetOrCreateCounter(name)
	}
	return m
}

func (m *dnsMetrics) countQuery(isUDP bool) {
	if isUDP {
		m.udpQueries.Inc()
	} else {
		m.tcpQueries.Inc()
	}
}

func (m *dnsMetrics) countReply(rcode uint16) {
	if counter, ok := m.replies[rcode]; ok {
		counter.Inc()
	} else {
		m.otherReplies.Inc()
	}
}
