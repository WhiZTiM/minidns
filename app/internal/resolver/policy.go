package resolver

import "codeberg.org/miekg/dns"

// DnsExchangePolicy decides which networks a query is sent over, and when it is sent again. It calls
// send with the network to use, "udp" or "tcp", and returns the reply to use.
type DnsExchangePolicy func(send func(network string) (*dns.Msg, error)) (*dns.Msg, error)

// UDPFirst is a [DnsExchangePolicy] that sends a query over UDP, and repeats it over TCP if the reply
// was truncated.
func UDPFirst(send func(network string) (*dns.Msg, error)) (*dns.Msg, error) {
	reply, err := send("udp")
	if err != nil || !reply.Truncated {
		return reply, err
	}
	return send("tcp")
}
