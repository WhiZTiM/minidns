package dnsserver

import (
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/WhiZTiM/minidns/app/internal/utl"
)

// subnetsMaxAge is how long the machine's subnets are kept before they are read again. They can change while
// the server runs, above all with IPv6, where the internet provider may assign a new prefix.
const subnetsMaxAge = 10 * time.Second

// LocalNetworks knows which addresses are on a local network, so that minidns does not answer the whole
// internet.
type LocalNetworks struct {
	lock    sync.Mutex
	subnets []netip.Prefix // Of this machine's network interfaces.
	readAt  time.Time
}

// IsLocal reports whether addr is a loopback, private or link-local address, or in a subnet that this machine
// is connected to.
func (n *LocalNetworks) IsLocal(addr netip.Addr, clock utl.Clock) bool {
	addr = addr.Unmap().WithZone("")
	if addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() {
		return true
	}

	n.lock.Lock()
	defer n.lock.Unlock()
	if now := clock.Now(); n.readAt.IsZero() || now.Sub(n.readAt) > subnetsMaxAge {
		n.readAt = now
		// After an error, the subnets read before are the best guess.
		if interfaceAddrs, err := net.InterfaceAddrs(); err == nil {
			n.subnets = parseSubnets(interfaceAddrs)
		}
	}
	for _, subnet := range n.subnets {
		if subnet.Contains(addr) {
			return true
		}
	}
	return false
}

func parseSubnets(interfaceAddrs []net.Addr) []netip.Prefix {
	var subnets []netip.Prefix
	for _, interfaceAddr := range interfaceAddrs {
		subnet, err := netip.ParsePrefix(interfaceAddr.String())
		if err != nil || subnet.Bits() == 0 { // A /0 would make every address local.
			continue
		}
		subnets = append(subnets, subnet.Masked())
	}
	return subnets
}
