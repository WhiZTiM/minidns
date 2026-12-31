package api

import (
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
)

// HostChecker decides which names and addresses in a Host header belong to this server. Refusing the others stops DNS
// rebinding, where the name of a hostile web page is made to lead here.
type HostChecker interface {
	// IsOwnHost gets the host without its port, in lower case.
	IsOwnHost(host string) bool
}

// AllowedHosts is the [HostChecker] of RFC 0008: loopback, the addresses of this node, the name of the system, that
// name with ".local", and names from the configuration.
type AllowedHosts struct {
	names    map[string]bool
	addrs    map[netip.Addr]bool
	ownAddrs func() ([]netip.Addr, error)
}

// NewAllowedHosts takes the name of the system, which may be empty, a function that returns the current addresses of
// the node, and names or IP addresses from the configuration, without ports.
func NewAllowedHosts(systemName string, ownAddrs func() ([]netip.Addr, error), configured ...string) (*AllowedHosts, error) {
	h := &AllowedHosts{
		names:    map[string]bool{"localhost": true},
		addrs:    map[netip.Addr]bool{},
		ownAddrs: ownAddrs,
	}
	if name := normaliseHost(systemName); name != "" {
		h.names[name] = true
		h.names[name+".local"] = true
	}
	for _, entry := range configured {
		if addr, err := netip.ParseAddr(entry); err == nil {
			h.addrs[normaliseAddr(addr)] = true
			continue
		}
		name := normaliseHost(entry)
		if name == "" || len(name) > maxNodeNameLength || !isMadeOf(name, "-._") {
			return nil, fmt.Errorf("allowed host %q is not a host name or an IP address without a port", entry)
		}
		h.names[name] = true
	}
	return h, nil
}

// NewSystemAllowedHosts is [NewAllowedHosts] with the name and the addresses of the system that this runs on.
func NewSystemAllowedHosts(configured ...string) (*AllowedHosts, error) {
	name, err := os.Hostname()
	if err != nil {
		name = "" // The addresses still work.
	}
	return NewAllowedHosts(name, interfaceAddrs, configured...)
}

// IsOwnHost implements [HostChecker].
func (h *AllowedHosts) IsOwnHost(host string) bool {
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return h.names[host]
	}
	addr = normaliseAddr(addr)
	if addr.IsLoopback() || h.addrs[addr] {
		return true
	}
	// Read each time, because an address can change while the server runs.
	own, err := h.ownAddrs()
	if err != nil {
		return false
	}
	for _, candidate := range own {
		if normaliseAddr(candidate) == addr {
			return true
		}
	}
	return false
}

func normaliseAddr(addr netip.Addr) netip.Addr { return addr.Unmap().WithZone("") }

func normaliseHost(host string) string { return strings.ToLower(strings.TrimSuffix(host, ".")) }

func interfaceAddrs() ([]netip.Addr, error) {
	found, err := net.InterfaceAddrs()
	if err != nil {
		return nil, err
	}
	addrs := make([]netip.Addr, 0, len(found))
	for _, addr := range found {
		if prefix, err := netip.ParsePrefix(addr.String()); err == nil {
			addrs = append(addrs, prefix.Addr())
		}
	}
	return addrs, nil
}

// splitHostHeader returns the host of a Host header without its port and brackets.
func splitHostHeader(header string) (host string, ok bool) {
	var port string
	hasPort := false
	if inBrackets, isBracketed := strings.CutPrefix(header, "["); isBracketed {
		var after string
		if host, after, ok = strings.Cut(inBrackets, "]"); !ok {
			return "", false
		}
		if addr, err := netip.ParseAddr(host); err != nil || !addr.Is6() {
			return "", false
		}
		if after != "" {
			if port, hasPort = strings.CutPrefix(after, ":"); !hasPort {
				return "", false
			}
		}
	} else {
		host, port, hasPort = strings.Cut(header, ":")
	}
	if hasPort && port != "" && !isAllDigits(port) {
		return "", false
	}
	host = normaliseHost(host)
	return host, host != ""
}
