// Package resolver turns hostnames into IP addresses.
package resolver

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
)

// udpSize is the largest UDP reply to accept. It avoids IP fragmentation on common networks.
const udpSize = 1232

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

// NewUpstream returns a resolver with the given options applied over the defaults.
func NewUpstream(opts ...UpstreamOption) *Upstream {
	u := &Upstream{
		provider: DefaultProvider(),
		policy:   UDPFirst,
		client:   dns.NewClient(),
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
		reply, err := u.exchange(ctx, server, hostname, qtype)
		if err != nil {
			return nil, fmt.Errorf("look up using %s: %w", server.Addr, err)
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

// exchange sends one query to server and returns the reply.
func (u *Upstream) exchange(ctx context.Context, server UpstreamResolver, hostname string, qtype uint16) (*dns.Msg, error) {
	newQuery := func() *dns.Msg {
		query := dns.NewMsg(hostname, qtype)
		query.UDPSize = udpSize
		return query
	}

	var reply *dns.Msg
	var err error
	switch server.Protocol {
	case ProtocolPlain:
		reply, err = u.policy(func(network string) (*dns.Msg, error) {
			reply, _, err := u.client.Exchange(ctx, newQuery(), network, server.Addr.String())
			return reply, err
		})
	case ProtocolDoT:
		reply, err = exchangeDoT(ctx, server, newQuery())
	default:
		err = fmt.Errorf("unknown protocol %d", server.Protocol)
	}
	if err != nil {
		return nil, err
	}
	if reply.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("server replied %s", dnsutil.RcodeToString(reply.Rcode))
	}
	return reply, nil
}
