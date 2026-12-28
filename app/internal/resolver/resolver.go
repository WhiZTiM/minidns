// Package resolver turns hostnames into IP addresses.
package resolver

import (
	"context"
	"errors"
	"fmt"
	"net/netip"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
)

// udpSize is the largest UDP reply to accept. It avoids IP fragmentation on common networks.
const udpSize = 1232

// Resolver looks up the IP addresses of a hostname.
type Resolver interface {
	// Lookup returns at least one address, or an error.
	Lookup(ctx context.Context, hostname string) ([]netip.Addr, error)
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

// WithExchangePolicy sets how queries are sent. The default is [UDPFirst].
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
func (u *Upstream) Lookup(ctx context.Context, hostname string) ([]netip.Addr, error) {
	if hostname == "" || !dnsutil.IsName(hostname) {
		return nil, errors.New("invalid hostname")
	}
	server := u.provider.NextServer().String()

	var addrs []netip.Addr
	for _, qtype := range []uint16{dns.TypeA, dns.TypeAAAA} {
		reply, err := u.exchange(ctx, server, hostname, qtype)
		if err != nil {
			return nil, fmt.Errorf("look up using %s: %w", server, err)
		}
		for _, rr := range reply.Answer {
			switch rr := rr.(type) {
			case *dns.A:
				addrs = append(addrs, rr.Addr)
			case *dns.AAAA:
				addrs = append(addrs, rr.Addr)
			}
		}
	}
	if len(addrs) == 0 {
		return nil, fmt.Errorf("look up using %s: no addresses found", server)
	}
	return addrs, nil
}

// exchange sends one query to server and returns the reply.
func (u *Upstream) exchange(ctx context.Context, server, hostname string, qtype uint16) (*dns.Msg, error) {
	reply, err := u.policy(func(network string) (*dns.Msg, error) {
		query := dns.NewMsg(hostname, qtype)
		query.UDPSize = udpSize
		reply, _, err := u.client.Exchange(ctx, query, network, server)
		return reply, err
	})
	if err != nil {
		return nil, err
	}
	if reply.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("server replied %s", dnsutil.RcodeToString(reply.Rcode))
	}
	return reply, nil
}
