package resolver

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
	"github.com/VictoriaMetrics/metrics"
)

// startServer runs a DNS server on a loopback port, over both UDP and TCP, and returns a resolver
// that uses it.
func startServer(t *testing.T, opts ...UpstreamOption) *Upstream {
	t.Helper()
	var pc net.PacketConn
	var ln net.Listener
	var err error
	for range 10 { // The free UDP port that the system picks may be in use for TCP.
		pc, err = net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		ln, err = net.Listen("tcp", pc.LocalAddr().String())
		if err == nil {
			break
		}
		pc.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	serve := func(network string, pc net.PacketConn, ln net.Listener) {
		srv := dns.NewServer()
		srv.Net, srv.PacketConn, srv.Listener = network, pc, ln
		srv.Handler = dns.HandlerFunc(func(_ context.Context, w dns.ResponseWriter, r *dns.Msg) {
			answer(t, network, w, r)
		})
		started := make(chan struct{})
		srv.NotifyStartedFunc = func(context.Context) { close(started) }
		go srv.ListenAndServe()
		<-started
		t.Cleanup(func() { srv.Shutdown(context.Background()) })
	}
	serve("udp", pc, nil)
	serve("tcp", nil, ln)

	provider, err := NewStaticProvider(UpstreamResolver{
		Addr: netip.MustParseAddrPort(pc.LocalAddr().String()),
	})
	if err != nil {
		t.Fatal(err)
	}
	return NewUpstream(append(opts, WithProvider(provider))...)
}

func answer(t *testing.T, network string, w dns.ResponseWriter, r *dns.Msg) {
	name, qtype := r.Question[0].Header().Name, dns.RRToType(r.Question[0])
	m := dnsutil.SetReply(r)
	var records []string
	switch name {
	case "both.example.com.":
		records = []string{
			"both.example.com. 60 IN CNAME alias.example.com.",
			"alias.example.com. 60 IN CNAME target.example.com.",
		}
		if qtype == dns.TypeA {
			records = append(records, "target.example.com. 60 IN A 192.0.2.1")
		} else {
			records = append(records, "target.example.com. 60 IN AAAA 2001:db8::1")
		}
	case "dangling.example.com.":
		records = []string{"dangling.example.com. 60 IN CNAME empty.example.com."}
	case "truncated.example.com.":
		if network == "udp" {
			m.Truncated = true
		} else if qtype == dns.TypeA {
			records = []string{"truncated.example.com. 60 IN A 192.0.2.2"}
		}
	case "empty.example.com.":
	default:
		m.Rcode = dns.RcodeNameError
	}
	for _, s := range records {
		rr, err := dns.New(s)
		if err != nil {
			t.Error(err)
			return
		}
		m.Answer = append(m.Answer, rr)
	}
	if err := m.Pack(); err != nil {
		t.Error(err)
		return
	}
	io.Copy(w, m)
}

func TestLookup(t *testing.T) {
	u := startServer(t)
	for _, tt := range []struct {
		hostname string
		cnames   []string
		want     []string
		wantErr  string
	}{
		{
			hostname: "both.example.com",
			cnames:   []string{"alias.example.com.", "target.example.com."},
			want:     []string{"192.0.2.1", "2001:db8::1"},
		},
		{hostname: "dangling.example.com", cnames: []string{"empty.example.com."}},
		{hostname: "truncated.example.com", want: []string{"192.0.2.2"}},
		{hostname: "empty.example.com", wantErr: "no addresses found"},
		{hostname: "missing.example.com", wantErr: "NXDOMAIN"},
		{hostname: "", wantErr: "invalid hostname"},
		{hostname: "a..example.com", wantErr: "invalid hostname"},
		{hostname: strings.Repeat("a", 64) + ".example.com", wantErr: "invalid hostname"},
	} {
		t.Run(tt.hostname, func(t *testing.T) {
			result, err := u.Lookup(t.Context(), tt.hostname)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, addr := range result.Addrs {
				got = append(got, addr.String())
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("addresses = %v, want %v", got, tt.want)
			}
			if !slices.Equal(result.CNAMEs, tt.cnames) {
				t.Errorf("CNAMEs = %v, want %v", result.CNAMEs, tt.cnames)
			}
		})
	}
}

func TestStaticProvider(t *testing.T) {
	if _, err := NewStaticProvider(); err == nil {
		t.Error("expected an error for an empty list")
	}

	seen := map[string]bool{}
	p := DefaultProvider()
	for range 200 { // The chance of missing either server is 2^-199.
		seen[p.NextServer().Addr.String()] = true
	}
	if len(seen) != 2 || !seen["1.1.1.1:53"] || !seen["8.8.8.8:53"] {
		t.Errorf("servers chosen = %v, want both 1.1.1.1:53 and 8.8.8.8:53", seen)
	}
}

func TestWithExchangePolicy(t *testing.T) {
	var calls int
	u := startServer(t, WithExchangePolicy(func(send func(string) (*dns.Msg, error)) (*dns.Msg, error) {
		calls++
		return send("tcp")
	}))
	if _, err := u.Lookup(t.Context(), "both.example.com"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 { // One for A and one for AAAA.
		t.Errorf("policy called %d times, want 2", calls)
	}
}

// listProvider returns its servers in order, and records which servers it was told had failed.
type listProvider struct {
	servers []UpstreamResolver
	failed  [][]UpstreamResolver
}

func (p *listProvider) NextServer(failed ...UpstreamResolver) UpstreamResolver {
	p.failed = append(p.failed, slices.Clone(failed))
	return p.servers[len(p.failed)-1]
}

func TestForwardTriesAnotherServer(t *testing.T) {
	// It takes queries and never answers.
	silent, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { silent.Close() })
	bad := UpstreamResolver{Addr: netip.MustParseAddrPort(silent.LocalAddr().String())}
	good := startServer(t).provider.NextServer()

	for _, tt := range []struct {
		name     string
		servers  []UpstreamResolver
		query    string
		rcode    uint16
		attempts int
		isError  bool
	}{
		{name: "first works", servers: []UpstreamResolver{good}, query: "both.example.com", attempts: 1},
		{name: "no such name is an answer", servers: []UpstreamResolver{good}, query: "missing.example.com", rcode: dns.RcodeNameError, attempts: 1},
		{name: "second works", servers: []UpstreamResolver{bad, good}, query: "both.example.com", attempts: 2},
		{name: "none works", servers: []UpstreamResolver{bad, bad}, query: "both.example.com", attempts: 2, isError: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			provider := &listProvider{servers: tt.servers}
			start := time.Now()
			set := metrics.NewSet()
			upstream := NewUpstream(
				WithProvider(provider),
				WithMetrics(set),
			)
			reply, err := upstream.Forward(t.Context(), dns.NewMsg(tt.query, dns.TypeA))
			if (err != nil) != tt.isError {
				t.Fatalf("error = %v, want an error: %t", err, tt.isError)
			}
			if err == nil && reply.Rcode != tt.rcode {
				t.Errorf("rcode = %d, want %d", reply.Rcode, tt.rcode)
			}
			if len(provider.failed) != tt.attempts {
				t.Fatalf("%d attempts, want %d", len(provider.failed), tt.attempts)
			}
			if tt.attempts == 2 && !slices.Equal(provider.failed[1], tt.servers[:1]) {
				t.Errorf("the second attempt avoids %v, want %v", provider.failed[1], tt.servers[:1])
			}
			failures := tt.attempts - 1
			if tt.isError {
				failures = tt.attempts
			}
			// The first server is the only one that fails here.
			counter := fmt.Sprintf(`minidns_upstream_failures_total{server=%q}`, tt.servers[0].Addr)
			counted := set.GetOrCreateCounter(counter).Get()
			if counted != uint64(failures) {
				t.Errorf("%d failures counted, want %d", counted, failures)
			}
			if elapsed := time.Since(start); elapsed > 5*time.Second {
				t.Errorf("took %s, longer than clients wait", elapsed)
			}
		})
	}
}

func TestStaticProviderAvoidsFailedServers(t *testing.T) {
	a := UpstreamResolver{Addr: netip.MustParseAddrPort("192.0.2.1:53")}
	b := UpstreamResolver{Addr: netip.MustParseAddrPort("192.0.2.2:53")}
	p, err := NewStaticProvider(a, b)
	if err != nil {
		t.Fatal(err)
	}
	for range 100 {
		if got := p.NextServer(a); got != b {
			t.Fatalf("got %s, which failed", got.Addr)
		}
		if got := p.NextServer(a, b); got != a && got != b {
			t.Fatalf("got %v when every server failed", got)
		}
	}
}
