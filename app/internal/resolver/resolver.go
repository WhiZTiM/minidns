// Package resolver turns hostnames into IP addresses.
package resolver

import (
	"context"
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
	client   *dns.Client
}

// NewUpstream returns a resolver that uses the servers from provider.
func NewUpstream(provider Provider) *Upstream {
	return &Upstream{provider: provider, client: dns.NewClient()}
}

// Lookup implements [Resolver]. It asks one server for both the IPv4 and IPv6 addresses.
func (u *Upstream) Lookup(ctx context.Context, hostname string) ([]netip.Addr, error) {
	if hostname == "" || !dnsutil.IsName(hostname) {
		return nil, fmt.Errorf("invalid hostname %q", hostname)
	}
	server := u.provider.NextServer().String()

	var addrs []netip.Addr
	for _, qtype := range []uint16{dns.TypeA, dns.TypeAAAA} {
		reply, err := u.exchange(ctx, server, hostname, qtype)
		if err != nil {
			return nil, fmt.Errorf("look up %s using %s: %w", hostname, server, err)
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
		return nil, fmt.Errorf("look up %s using %s: no addresses found", hostname, server)
	}
	return addrs, nil
}

// exchange sends one query over UDP, and repeats it over TCP if the reply was truncated.
func (u *Upstream) exchange(ctx context.Context, server, hostname string, qtype uint16) (*dns.Msg, error) {
	var reply *dns.Msg
	for _, network := range []string{"udp", "tcp"} {
		query := dns.NewMsg(hostname, qtype)
		query.UDPSize = udpSize
		var err error
		if reply, _, err = u.client.Exchange(ctx, query, network, server); err != nil {
			return nil, err
		}
		if !reply.Truncated {
			break
		}
	}
	if reply.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("server replied %s", dnsutil.RcodeToString(reply.Rcode))
	}
	return reply, nil
}
