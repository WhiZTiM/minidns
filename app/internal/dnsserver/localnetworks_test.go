package dnsserver

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	"codeberg.org/miekg/dns"

	"github.com/WhiZTiM/minidns/app/internal/utl"
)

func TestIsLocal(t *testing.T) {
	n := &LocalNetworks{
		subnets: []netip.Prefix{
			netip.MustParsePrefix("198.51.100.0/24"),
			netip.MustParsePrefix("2001:db8:0:1::/64"),
		},
		readAt: time.Now().Add(time.Hour), // Keeps this machine's own subnets out of the test.
	}
	for addr, want := range map[string]bool{
		"127.0.0.1":           true,
		"::1":                 true,
		"10.1.2.3":            true,
		"172.16.0.1":          true,
		"192.168.1.1":         true,
		"::ffff:192.168.1.1":  true,
		"169.254.1.1":         true,
		"fe80::1%eth0":        true,
		"fd00::1":             true,
		"198.51.100.7":        true,
		"::ffff:198.51.100.7": true,
		"2001:db8:0:1::7":     true,
		"198.51.101.7":        false,
		"::ffff:198.51.101.7": false,
		"2001:db8:0:2::7":     false,
		"100.64.0.1":          false,
		"172.32.0.1":          false,
	} {
		if got := n.IsLocal(netip.MustParseAddr(addr), &utl.SystemClock{}); got != want {
			t.Errorf("IsLocal(%s) = %t, want %t", addr, got, want)
		}
	}
}

func TestIsLocalReadsSubnetsAgain(t *testing.T) {
	old := netip.MustParsePrefix("198.51.100.0/24")
	n := &LocalNetworks{
		subnets: []netip.Prefix{old},
		readAt:  time.Now().Add(-time.Minute),
	}
	if n.IsLocal(old.Addr(), &utl.SystemClock{}) {
		t.Error("a subnet that is gone still counts as local")
	}
	if len(n.subnets) == 0 {
		t.Error("this machine's subnets were not read")
	}
}

func TestParseSubnetsIgnoresDefaultRoute(t *testing.T) {
	got := parseSubnets([]net.Addr{
		&net.IPNet{IP: net.IPv4zero, Mask: net.CIDRMask(0, 32)},
		&net.IPNet{IP: net.IPv4(192, 0, 2, 5), Mask: net.CIDRMask(24, 32)},
	})
	if len(got) != 1 || got[0] != netip.MustParsePrefix("192.0.2.0/24") {
		t.Errorf("got %v", got)
	}
}

// fakeWriter is a client at any address, whose reply is kept.
type fakeWriter struct {
	dns.ResponseWriter
	remote net.Addr
	reply  []byte
}

func (w *fakeWriter) RemoteAddr() net.Addr { return w.remote }
func (w *fakeWriter) Conn() net.Conn       { return nil }
func (w *fakeWriter) Write(p []byte) (int, error) {
	w.reply = append(w.reply, p...)
	return len(p), nil
}

func TestDNSServiceRefusesOtherNetworks(t *testing.T) {
	s := NewDNSService("127.0.0.1:0", startFakeUpstream(t))
	s.localNetworks.readAt = time.Now().Add(time.Hour) // No subnets, whatever this machine is connected to.
	for addr, want := range map[string]uint16{
		"192.168.1.7":  dns.RcodeSuccess,
		"198.51.100.7": dns.RcodeRefused,
		"2001:db8::7":  dns.RcodeRefused,
	} {
		query := dns.NewMsg("small.example.com", dns.TypeA)
		if err := query.Pack(); err != nil {
			t.Fatal(err)
		}
		w := &fakeWriter{remote: &net.UDPAddr{IP: net.ParseIP(addr), Port: 5000}}
		s.answerQuery(context.Background(), w, query)
		reply := &dns.Msg{Data: w.reply}
		if err := reply.Unpack(); err != nil {
			t.Fatal(err)
		}
		if reply.Rcode != want {
			t.Errorf("%s: rcode = %d, want %d", addr, reply.Rcode, want)
		}
	}
}
