package dnsserver

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/netip"
	"runtime"
	"testing"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"

	"github.com/WhiZTiM/minidns/app/internal/ratelimiter"
	"github.com/WhiZTiM/minidns/app/internal/resolver"
)

func listenWithRetry(t *testing.T, s *DNSService) {
	t.Helper()
	err := s.Listen()
	for range 10 { // The free UDP port that the system picks may be in use for TCP.
		if err == nil {
			break
		}
		err = s.Listen()
	}
	if err != nil {
		t.Fatal(err)
	}
}

// startService serves on a loopback port until the test ends.
func startService(t *testing.T, addr string, upstream *resolver.Upstream, opts ...DNSServiceOption) (serviceAddr string) {
	t.Helper()
	s := NewDNSService(addr, upstream, opts...)
	listenWithRetry(t, s)
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan error, 1)
	go func() { stopped <- s.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-stopped:
			if err != nil {
				t.Errorf("Run returned %v after a shutdown", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("the service did not stop")
		}
	})
	return s.packetConn.LocalAddr().String()
}

func newUpstream(t *testing.T, addr string) *resolver.Upstream {
	t.Helper()
	provider, err := resolver.NewStaticProvider(resolver.UpstreamResolver{Addr: netip.MustParseAddrPort(addr)})
	if err != nil {
		t.Fatal(err)
	}
	return resolver.NewUpstream(resolver.WithProvider(provider))
}

// listenOnFreePort opens the same loopback port for UDP and TCP.
func listenOnFreePort(t *testing.T) (net.PacketConn, net.Listener) {
	t.Helper()
	var err error
	for range 10 { // The free UDP port that the system picks may be in use for TCP.
		var packetConn net.PacketConn
		packetConn, err = net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			break
		}
		var listener net.Listener
		listener, err = net.Listen("tcp", packetConn.LocalAddr().String())
		if err == nil {
			return packetConn, listener
		}
		packetConn.Close()
	}
	t.Fatal(err)
	return nil, nil
}

// startFakeUpstream runs a DNS server on a loopback port, over UDP and TCP.
func startFakeUpstream(t *testing.T) *resolver.Upstream {
	t.Helper()
	packetConn, listener := listenOnFreePort(t)
	udpServer, tcpServer := dns.NewServer(), dns.NewServer()
	udpServer.PacketConn, tcpServer.Listener = packetConn, listener
	for _, server := range []*dns.Server{udpServer, tcpServer} {
		server.Handler = dns.HandlerFunc(answerAsUpstream)
		started := make(chan struct{})
		server.NotifyStartedFunc = func(context.Context) { close(started) }
		go server.ListenAndServe()
		<-started
		t.Cleanup(func() { server.Shutdown(context.Background()) })
	}
	return newUpstream(t, packetConn.LocalAddr().String())
}

func answerAsUpstream(_ context.Context, w dns.ResponseWriter, r *dns.Msg) {
	reply := dnsutil.SetReply(r)
	records := 0
	switch r.Question[0].Header().Name {
	case "small.example.com.":
		records = 1
	case "large.example.com.":
		if _, isUDP := w.Conn().(*net.UDPConn); isUDP {
			reply.Truncated = true
		} else {
			records = 200
		}
	case "other.example.com.":
		reply.Question = dns.NewMsg("wrong.example.com", dns.TypeA).Question
	default:
		reply.Rcode = dns.RcodeNameError
	}
	for i := range records {
		rr, err := dns.New(fmt.Sprintf("%s 60 IN A 192.0.2.%d", r.Question[0].Header().Name, i+1))
		if err != nil {
			panic(err)
		}
		reply.Answer = append(reply.Answer, rr)
	}
	io.Copy(w, reply)
}

func TestDNSServiceForwards(t *testing.T) {
	addr := startService(t, "127.0.0.1:0", startFakeUpstream(t))
	for _, tt := range []struct {
		name      string
		network   string
		udpSize   uint16
		rcode     uint16
		answers   int
		truncated bool
	}{
		{name: "small.example.com", network: "udp", answers: 1},
		{name: "small.example.com", network: "udp", udpSize: 4096, answers: 1},
		{name: "small.example.com", network: "tcp", answers: 1},
		{name: "large.example.com", network: "udp", truncated: true},
		{name: "large.example.com", network: "udp", udpSize: 4096, truncated: true},
		{name: "large.example.com", network: "tcp", answers: 200},
		{name: "missing.example.com", network: "udp", rcode: dns.RcodeNameError},
		{name: "other.example.com", network: "udp", rcode: dns.RcodeServerFailure},
	} {
		t.Run(fmt.Sprintf("%s %s %d", tt.name, tt.network, tt.udpSize), func(t *testing.T) {
			query := dns.NewMsg(tt.name, dns.TypeA)
			query.UDPSize = tt.udpSize
			id := query.ID
			reply, err := dns.Exchange(t.Context(), query, tt.network, addr)
			if err != nil {
				t.Fatal(err)
			}
			if reply.ID != id || !reply.RecursionAvailable || reply.Question[0].Header().Name != tt.name+"." {
				t.Errorf("unexpected header or question in %s", reply)
			}
			if reply.Rcode != tt.rcode || len(reply.Answer) != tt.answers || reply.Truncated != tt.truncated {
				t.Errorf(
					"rcode %d, %d answers, truncated %t; want %d, %d, %t",
					reply.Rcode, len(reply.Answer), reply.Truncated,
					tt.rcode, tt.answers, tt.truncated,
				)
			}
		})
	}
}

func TestDNSServiceUpstreamDown(t *testing.T) {
	unused, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	unused.Close()
	addr := startService(t, "127.0.0.1:0", newUpstream(t, unused.LocalAddr().String()))
	reply, err := dns.Exchange(t.Context(), dns.NewMsg("example.com", dns.TypeA), "udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	if reply.Rcode != dns.RcodeServerFailure {
		t.Errorf("rcode = %d, want SERVFAIL", reply.Rcode)
	}
}

func TestDNSServiceRefusesClientOverLimit(t *testing.T) {
	limiter, err := ratelimiter.NewClientRateLimiter(1, 2) // One more query per second.
	if err != nil {
		t.Fatal(err)
	}
	addr := startService(
		t,
		"127.0.0.1:0",
		startFakeUpstream(t),
		WithClientRateLimiter(limiter),
	)
	// UDP and TCP share the limit.
	for i, tt := range []struct {
		network string
		rcode   uint16
	}{
		{"udp", dns.RcodeSuccess},
		{"tcp", dns.RcodeSuccess},
		{"udp", dns.RcodeRefused},
		{"tcp", dns.RcodeRefused},
	} {
		reply, err := dns.Exchange(t.Context(), dns.NewMsg("small.example.com", dns.TypeA), tt.network, addr)
		if err != nil {
			t.Fatal(err)
		}
		if reply.Rcode != tt.rcode {
			t.Errorf("query %d over %s: rcode = %d, want %d", i, tt.network, reply.Rcode, tt.rcode)
		}
	}
}

func TestDNSServiceListensOnEveryAddress(t *testing.T) {
	for _, listenAddr := range []string{"0.0.0.0:0", "[::]:0", ":0"} {
		t.Run(listenAddr, func(t *testing.T) {
			if runtime.GOOS == "darwin" && listenAddr != "0.0.0.0:0" {
				t.Skip("does not work on macOS, see DNSService.Listen")
			}
			addr := startService(t, listenAddr, startFakeUpstream(t))
			port := netip.MustParseAddrPort(addr).Port()
			reply, err := dns.Exchange(
				t.Context(),
				dns.NewMsg("small.example.com", dns.TypeA),
				"udp",
				netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), port).String(),
			)
			if err != nil {
				t.Fatal(err)
			}
			if len(reply.Answer) != 1 {
				t.Errorf("got %d answers, want 1", len(reply.Answer))
			}
		})
	}
}

// Malformed queries must neither stop the service nor get an answer from the upstream.
func TestDNSServiceSurvivesMalformedQueries(t *testing.T) {
	addr := startService(t, "127.0.0.1:0", startFakeUpstream(t))
	conn, err := net.Dial("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	query := dns.NewMsg("small.example.com", dns.TypeA)
	query.UDPSize = 1232
	if err := query.Pack(); err != nil {
		t.Fatal(err)
	}
	valid := query.Data[dns.MsgPrefixSize:]
	for length := range len(valid) { // Every way to cut it short.
		if _, err := conn.Write(valid[:length]); err != nil {
			t.Fatal(err)
		}
	}
	for i := range valid { // Every byte damaged.
		damaged := append([]byte(nil), valid...)
		damaged[i] ^= 0xff
		if _, err := conn.Write(damaged); err != nil {
			t.Fatal(err)
		}
	}

	reply, err := dns.Exchange(t.Context(), dns.NewMsg("small.example.com", dns.TypeA), "udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	if len(reply.Answer) != 1 {
		t.Errorf("got %d answers, want 1", len(reply.Answer))
	}
}

func TestDNSServiceAddressInUse(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	if err := NewDNSService(busy.Addr().String(), resolver.NewUpstream()).Listen(); err == nil {
		t.Fatal("expected an error")
	}
	// The UDP port was free, and must be free again.
	conn, err := net.ListenPacket("udp", busy.Addr().String())
	if err != nil {
		t.Fatalf("the UDP port was left open: %v", err)
	}
	conn.Close()
}

func TestDNSServiceStopsWhenListenerFails(t *testing.T) {
	s := NewDNSService("127.0.0.1:0", resolver.NewUpstream())
	listenWithRetry(t, s)
	s.listener.Close()
	if err := s.Run(t.Context()); err == nil {
		t.Error("expected an error")
	}
}
