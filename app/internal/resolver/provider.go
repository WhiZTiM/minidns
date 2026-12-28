package resolver

import (
	"errors"
	"math/rand/v2"
	"net/netip"
)

// Provider chooses the DNS server to send a lookup to.
type Provider interface {
	NextServer() netip.AddrPort
}

// StaticProvider picks at random from a fixed list of servers.
type StaticProvider struct {
	servers []netip.AddrPort
}

// NewStaticProvider returns a provider for servers, which must not be empty.
func NewStaticProvider(servers ...netip.AddrPort) (*StaticProvider, error) {
	if len(servers) == 0 {
		return nil, errors.New("no DNS servers given")
	}
	return &StaticProvider{servers: servers}, nil
}

// DefaultProvider returns a provider for the public resolvers 1.1.1.1 and 8.8.8.8.
func DefaultProvider() *StaticProvider {
	return &StaticProvider{servers: []netip.AddrPort{
		netip.MustParseAddrPort("1.1.1.1:53"),
		netip.MustParseAddrPort("8.8.8.8:53"),
	}}
}

// NextServer implements [Provider].
func (p *StaticProvider) NextServer() netip.AddrPort {
	return p.servers[rand.IntN(len(p.servers))]
}
