// Package dnsserver answers DNS queries from clients.
package dnsserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/netip"
	"time"

	"codeberg.org/miekg/dns"
	"codeberg.org/miekg/dns/dnsutil"
	"github.com/VictoriaMetrics/metrics"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"

	"github.com/WhiZTiM/minidns/app/internal/ratelimiter"
	"github.com/WhiZTiM/minidns/app/internal/resolver"
	"github.com/WhiZTiM/minidns/app/internal/utl"
)

// maxUDPSize is the largest UDP reply to send. It avoids IP fragmentation on common networks.
const maxUDPSize = 1232

// DNSService answers DNS queries from local networks over UDP and TCP by forwarding them. Call [DNSService.Listen], then
// [DNSService.Run].
type DNSService struct {
	addr          string
	upstream      *resolver.Upstream
	localNetworks *LocalNetworks
	limiter       *ratelimiter.ClientRateLimiter
	clock         utl.Clock
	logger        *slog.Logger
	metrics       *dnsMetrics
	packetConn    net.PacketConn
	listener      net.Listener
}

// DNSServiceOption configures a [DNSService].
type DNSServiceOption func(*DNSService)

// WithLogger sets where the service logs. By default it does not log.
func WithLogger(logger *slog.Logger) DNSServiceOption {
	return func(s *DNSService) { s.logger = logger }
}

// WithMetrics adds the service's metrics to set. By default they are not visible anywhere.
func WithMetrics(set *metrics.Set) DNSServiceOption {
	return func(s *DNSService) { s.metrics = newDNSMetrics(set) }
}

// WithClientRateLimiter sets how many queries each client may send. The default is
// [ratelimiter.DefaultClientRateLimiter].
func WithClientRateLimiter(limiter *ratelimiter.ClientRateLimiter) DNSServiceOption {
	return func(s *DNSService) { s.limiter = limiter }
}

// NewDNSService returns a service for addr, as host:port, that forwards queries to upstream. It opens no
// ports.
func NewDNSService(addr string, upstream *resolver.Upstream, opts ...DNSServiceOption) *DNSService {
	s := &DNSService{
		addr:          addr,
		upstream:      upstream,
		localNetworks: new(LocalNetworks),
		limiter:       ratelimiter.DefaultClientRateLimiter(),
		clock:         &utl.SystemClock{},
		logger:        slog.New(slog.DiscardHandler),
		metrics:       newDNSMetrics(metrics.NewSet()),
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// Listen opens the UDP and TCP ports. If one cannot be opened, neither stays open. Queries are answered
// once [DNSService.Run] is called.
//
// On macOS, UDP replies to IPv4 clients are lost when listening on [::] or without a host, because the DNS
// library cannot send them from a socket for both IP versions. Use 0.0.0.0 there. Linux is not affected.
func (s *DNSService) Listen() error {
	udpNetwork, tcpNetwork := "udp", "tcp"
	if addrPort, err := netip.ParseAddrPort(s.addr); err == nil && addrPort.Addr().Is4() {
		// Otherwise Go also listens on IPv6 for 0.0.0.0.
		udpNetwork, tcpNetwork = "udp4", "tcp4"
	}
	packetConn, err := net.ListenPacket(udpNetwork, s.addr)
	if err != nil {
		return fmt.Errorf("open DNS listener: %w", err)
	}
	if err := reportDestination(packetConn); err != nil {
		packetConn.Close()
		return fmt.Errorf("configure DNS listener: %w", err)
	}
	// The actual address, so that TCP gets the same port as UDP when addr asks for any free one.
	listener, err := net.Listen(tcpNetwork, packetConn.LocalAddr().String())
	if err != nil {
		packetConn.Close()
		return fmt.Errorf("open DNS listener: %w", err)
	}
	s.packetConn, s.listener = packetConn, listener
	return nil
}

// reportDestination makes conn report the address each query was sent to, so that the reply can come from
// that address. It is only needed when conn listens on every address of a machine that has several.
func reportDestination(conn net.PacketConn) error {
	if !conn.LocalAddr().(*net.UDPAddr).IP.IsUnspecified() {
		return nil
	}
	err4 := ipv4.NewPacketConn(conn).SetControlMessage(ipv4.FlagDst|ipv4.FlagInterface, true)
	err6 := ipv6.NewPacketConn(conn).SetControlMessage(ipv6.FlagDst|ipv6.FlagInterface, true)
	if err4 != nil && err6 != nil { // One of them fails if conn has only one IP version.
		return errors.Join(err4, err6)
	}
	return nil
}

// Run answers queries until ctx is done or a listener fails, then stops both listeners. It returns nil after
// a clean shutdown. [DNSService.Listen] must have succeeded.
func (s *DNSService) Run(ctx context.Context) error {
	udpServer, tcpServer := dns.NewServer(), dns.NewServer()
	udpServer.PacketConn = s.packetConn
	tcpServer.Listener = s.listener

	stopped := make(chan error, 2)
	for _, server := range []*dns.Server{udpServer, tcpServer} {
		server.Handler = dns.HandlerFunc(s.answerQuery)
		started := make(chan struct{})
		server.NotifyStartedFunc = func(context.Context) { close(started) }
		go func() { stopped <- server.ListenAndServe() }()
		<-started // Shutdown does nothing to a server that has not started.
	}
	s.logger.Info("listening", "protocol", "dns", "address", s.packetConn.LocalAddr().String())

	var err error
	select {
	case <-ctx.Done():
		s.logger.Info("shutting down", "protocol", "dns")
	case stopErr := <-stopped:
		err = errors.Join(errors.New("DNS listener stopped"), stopErr)
	}
	udpServer.Shutdown(context.WithoutCancel(ctx))
	tcpServer.Shutdown(context.WithoutCancel(ctx))
	return err
}

// answerQuery turns query into its own reply and sends it.
func (s *DNSService) answerQuery(ctx context.Context, w dns.ResponseWriter, query *dns.Msg) {
	defer s.metrics.duration.UpdateDuration(time.Now())
	_, isUDP := w.Conn().(*net.UDPConn)
	s.metrics.countQuery(isUDP)

	// UDP and TCP addresses both have this method.
	client := w.RemoteAddr().(interface{ AddrPort() netip.AddrPort }).AddrPort().Addr()
	if !s.localNetworks.IsLocal(client, s.clock) {
		s.logger.Debug("query refused", "client", client, "error", "not on a local network")
		s.metrics.refusedNetwork.Inc()
		s.sendReply(w, dnsutil.SetReply(query), dns.RcodeRefused)
		return
	}
	if err := s.limiter.ConsumeOne(client, s.clock); err != nil {
		s.logger.Debug("query refused", "client", client, "error", err)
		s.metrics.refusedRate.Inc()
		s.sendReply(w, dnsutil.SetReply(query), dns.RcodeRefused)
		return
	}
	if err := query.Unpack(); err != nil {
		s.sendReply(w, dnsutil.SetReply(query), dns.RcodeFormatError)
		return
	}
	if query.Opcode != dns.OpcodeQuery {
		s.sendReply(w, dnsutil.SetReply(query), dns.RcodeNotImplemented)
		return
	}

	upstreamReply, err := s.upstream.Forward(ctx, query)
	reply := dnsutil.SetReply(query)
	reply.RecursionAvailable = true
	if err != nil {
		s.logger.Debug("query failed", "error", err) // The resolver logs when a server stops answering.
		s.sendReply(w, reply, dns.RcodeServerFailure)
		return
	}
	reply.AuthenticatedData = upstreamReply.AuthenticatedData
	reply.Answer = upstreamReply.Answer
	reply.Ns = upstreamReply.Ns
	reply.Extra = upstreamReply.Extra
	s.sendReply(w, reply, upstreamReply.Rcode)
}

// sendReply sends reply with rcode. Over UDP, a reply that is too large for the client is truncated, which
// tells the client to ask again over TCP.
func (s *DNSService) sendReply(w dns.ResponseWriter, reply *dns.Msg, rcode uint16) {
	reply.Rcode = rcode
	clientSize := min(max(reply.UDPSize, dns.MinMsgSize), maxUDPSize)
	if reply.UDPSize > 0 { // The client uses EDNS, so the reply says what we accept.
		reply.UDPSize = maxUDPSize
	}
	err := reply.Pack()
	_, isUDP := w.Conn().(*net.UDPConn)
	if err == nil && isUDP && len(reply.Data)-dns.MsgPrefixSize > int(clientSize) {
		dnsutil.Truncate(reply)
		err = reply.Pack()
	}
	if err == nil {
		_, err = io.Copy(w, reply)
	}
	if err != nil {
		s.logger.Debug("reply not sent", "error", err)
		return
	}
	s.metrics.countReply(rcode)
}
