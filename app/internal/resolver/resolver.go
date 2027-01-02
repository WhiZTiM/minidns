// Package resolver turns hostnames into IP addresses.
package resolver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
	"github.com/VictoriaMetrics/metrics"
)

// udpSize is the largest UDP reply to accept. It avoids IP fragmentation on common networks.
const udpSize = 1232

// Clients commonly wait 5 seconds for a reply, so both attempts must usually fit in that.
const (
	forwardAttempts = 2
	attemptTimeout  = 2 * time.Second
)

// Resolver looks up the aliases and IP addresses of a hostname.
type Resolver interface {
	// Lookup returns at least one alias or address, or an error.
	Lookup(ctx context.Context, hostname string) (*Result, error)
}

// Result is what a hostname resolves to.
type Result struct {
	// CNAMEs are the targets of the aliases followed, in the order the server gave them. They come
	// from the network and may contain any byte.
	CNAMEs []string
	Addrs  []netip.Addr
}

// Upstream is a [Resolver] that asks a recursive DNS server chosen by a [Provider].
type Upstream struct {
	provider Provider
	policy   DnsExchangePolicy
	client   *dns.Client
	metrics  *metrics.Set
	logger   *slog.Logger
	health   upstreamHealth
}

// UpstreamOption configures an [Upstream].
type UpstreamOption func(*Upstream)

// WithProvider sets where the DNS servers come from. The default is [DefaultProvider].
func WithProvider(provider Provider) UpstreamOption {
	return func(u *Upstream) { u.provider = provider }
}

// WithExchangePolicy sets how queries are sent to servers that use [ProtocolPlain]. The default is
// [UDPFirst].
func WithExchangePolicy(policy DnsExchangePolicy) UpstreamOption {
	return func(u *Upstream) { u.policy = policy }
}

// WithMetrics adds the number of queries and failures of each server to set. By default they are not visible
// anywhere.
func WithMetrics(set *metrics.Set) UpstreamOption {
	return func(u *Upstream) { u.metrics = set }
}

// WithLogger sets where to log that a server stopped answering queries from [Upstream.Forward], or answers again. By
// default that is not logged.
func WithLogger(logger *slog.Logger) UpstreamOption {
	return func(u *Upstream) { u.logger = logger }
}

// NewUpstream returns a resolver with the given options applied over the defaults.
func NewUpstream(opts ...UpstreamOption) *Upstream {
	u := &Upstream{
		provider: DefaultProvider(),
		policy:   UDPFirst,
		client:   dns.NewClient(),
		metrics:  metrics.NewSet(),
		logger:   slog.New(slog.DiscardHandler),
		health:   upstreamHealth{failures: make(map[UpstreamResolver]int)},
	}
	for _, opt := range opts {
		opt(u)
	}
	return u
}

// Lookup implements [Resolver]. It asks one server for both the IPv4 and IPv6 addresses.
// The replies include any CNAME records that lead to them, so those need no query of their own.
func (u *Upstream) Lookup(ctx context.Context, hostname string) (*Result, error) {
	if hostname == "" || !dnsutil.IsName(hostname) {
		return nil, errors.New("invalid hostname")
	}
	server := u.provider.NextServer()

	result := new(Result)
	for _, qtype := range []uint16{dns.TypeA, dns.TypeAAAA} {
		query := dns.NewMsg(hostname, qtype)
		query.UDPSize = udpSize
		reply, err := u.exchange(ctx, server, query)
		if err != nil {
			return nil, fmt.Errorf("look up using %s: %w", server.Addr, err)
		}
		if reply.Rcode != dns.RcodeSuccess {
			return nil, fmt.Errorf("look up using %s: server replied %s", server.Addr, dnsutil.RcodeToString(reply.Rcode))
		}
		for _, rr := range reply.Answer {
			switch rr := rr.(type) {
			case *dns.CNAME:
				// Both replies normally hold the same aliases.
				if !slices.Contains(result.CNAMEs, rr.Target) {
					result.CNAMEs = append(result.CNAMEs, rr.Target)
				}
			case *dns.A:
				result.Addrs = append(result.Addrs, rr.Addr)
			case *dns.AAAA:
				result.Addrs = append(result.Addrs, rr.Addr)
			}
		}
	}
	if len(result.CNAMEs) == 0 && len(result.Addrs) == 0 {
		return nil, fmt.Errorf("look up using %s: no addresses found", server.Addr)
	}
	return result, nil
}

// Forward sends a client's query to a server and returns the reply, whatever its response code. If there is no
// valid reply, it tries once more, with another server if there is one. The query must have exactly one
// question.
func (u *Upstream) Forward(ctx context.Context, query *dns.Msg) (*dns.Msg, error) {
	forwarded := &dns.Msg{Question: query.Question}
	forwarded.RecursionDesired = query.RecursionDesired
	forwarded.CheckingDisabled = query.CheckingDisabled
	forwarded.AuthenticatedData = query.AuthenticatedData
	forwarded.Security = query.Security
	forwarded.UDPSize = udpSize

	var failed []UpstreamResolver
	var errs []error
	for len(failed) < forwardAttempts && ctx.Err() == nil {
		server := u.provider.NextServer(failed...)
		attemptCtx, cancel := context.WithTimeout(ctx, attemptTimeout)
		reply, err := u.exchange(attemptCtx, server, forwarded)
		cancel()
		if err == nil {
			u.health.recordAnswer(server, u.logger)
			return reply, nil
		}
		if ctx.Err() == nil { // Otherwise the caller gave up, which says nothing about the server.
			u.health.recordFailure(server, err, u.logger)
		}
		failed = append(failed, server)
		errs = append(errs, fmt.Errorf("forward to %s: %w", server.Addr, err))
	}
	return nil, errors.Join(append(errs, ctx.Err())...)
}

// exchange sends query to server, with a new ID for each attempt, and returns the reply.
func (u *Upstream) exchange(ctx context.Context, server UpstreamResolver, query *dns.Msg) (_ *dns.Msg, err error) {
	// The servers come from the settings, so there are only a few.
	u.metrics.GetOrCreateCounter(fmt.Sprintf(`minidns_upstream_queries_total{server=%q}`, server.Addr)).Inc()
	failures := u.metrics.GetOrCreateCounter(fmt.Sprintf(`minidns_upstream_failures_total{server=%q}`, server.Addr))
	defer func() {
		if err != nil {
			failures.Inc()
		}
	}()

	newAttempt := func() *dns.Msg {
		attempt := query.Copy()
		attempt.ID = dns.ID()
		attempt.Data = nil
		return attempt
	}

	var reply *dns.Msg
	switch server.Protocol {
	case ProtocolPlain:
		reply, err = u.policy(func(network string) (*dns.Msg, error) {
			reply, _, err := u.client.Exchange(ctx, newAttempt(), network, server.Addr.String())
			return reply, err
		})
	case ProtocolDoT:
		reply, err = exchangeDoT(ctx, server, newAttempt())
	default:
		err = fmt.Errorf("unknown protocol %d", server.Protocol)
	}
	if err != nil {
		return nil, err
	}
	if !isSameQuestion(query, reply) {
		return nil, errors.New("reply is for a different question")
	}
	return reply, nil
}

func isSameQuestion(query, reply *dns.Msg) bool {
	if len(query.Question) != 1 || len(reply.Question) != 1 {
		return false
	}
	asked, answered := query.Question[0], reply.Question[0]
	return dns.RRToType(asked) == dns.RRToType(answered) &&
		asked.Header().Class == answered.Header().Class &&
		dnsutil.Canonical(asked.Header().Name) == dnsutil.Canonical(answered.Header().Name)
}
