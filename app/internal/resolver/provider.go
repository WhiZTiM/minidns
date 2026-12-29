package resolver

import (
	"crypto/x509"
	"errors"
	"math/rand/v2"
	"net/netip"
	"slices"
)

// Protocol is how queries travel to a DNS server.
type Protocol uint8

const (
	ProtocolPlain Protocol = iota // unencrypted, over UDP or TCP, usually on port 53
	ProtocolDoT                   // DNS over TLS, RFC 7858, usually on port 853
)

// UpstreamResolver is a DNS server that lookups can be sent to.
type UpstreamResolver struct {
	Protocol Protocol
	Addr     netip.AddrPort

	// ServerName is the name that the server's certificate must be valid for. If it is empty, the
	// certificate must be valid for the IP address in Addr. Only used with DoT.
	ServerName string
	// RootCAs are the certificate authorities to trust for this server, in place of the system's. Nil
	// means the system's. See [LoadRootCAs]. Only used with DoT.
	RootCAs *x509.CertPool
}

// Provider chooses the DNS server to send a lookup to.
type Provider interface {
	// NextServer avoids the servers in failed, unless there are no others.
	NextServer(failed ...UpstreamResolver) UpstreamResolver
}

// StaticProvider picks at random from a fixed list of servers.
type StaticProvider struct {
	servers []UpstreamResolver
}

// NewStaticProvider returns a provider for servers, which must not be empty.
func NewStaticProvider(servers ...UpstreamResolver) (*StaticProvider, error) {
	if len(servers) == 0 {
		return nil, errors.New("no DNS servers given")
	}
	return &StaticProvider{servers: servers}, nil
}

// DefaultProvider returns a provider for the public resolvers 1.1.1.1 and 8.8.8.8.
func DefaultProvider() *StaticProvider {
	return &StaticProvider{servers: []UpstreamResolver{
		{Addr: netip.MustParseAddrPort("1.1.1.1:53")},
		{Addr: netip.MustParseAddrPort("8.8.8.8:53")},
	}}
}

// DefaultDoTProvider returns a provider for the same resolvers as [DefaultProvider], over DNS over TLS.
func DefaultDoTProvider() *StaticProvider {
	return &StaticProvider{servers: []UpstreamResolver{
		{
			Protocol:   ProtocolDoT,
			Addr:       netip.MustParseAddrPort("1.1.1.1:853"),
			ServerName: "one.one.one.one",
		},
		{
			Protocol:   ProtocolDoT,
			Addr:       netip.MustParseAddrPort("8.8.8.8:853"),
			ServerName: "dns.google",
		},
	}}
}

// NextServer implements [Provider].
func (p *StaticProvider) NextServer(failed ...UpstreamResolver) UpstreamResolver {
	first := rand.IntN(len(p.servers))
	for i := range p.servers {
		server := p.servers[(first+i)%len(p.servers)]
		if !slices.Contains(failed, server) {
			return server
		}
	}
	return p.servers[first]
}
