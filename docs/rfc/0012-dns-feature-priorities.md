# 0012: DNS features and RFCs, in priority order

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

This RFC lists the DNS standards and behaviours that minidns will support, grouped by priority. It is
a checklist to plan against and to test against. The priorities map onto the phases in
[0002](0002-product-requirements.md).

## Motivation

"A DNS server" covers hundreds of RFCs. A forwarder for a home needs a small part of them done well.
Stating the order avoids both gaps that break ordinary clients and work on features nobody at home
will use.

## Proposal

The RFC numbers were checked in review. RFC 9462 and RFC 8375 were read in full, and the rest were
checked from memory. Each item should still be confirmed against the text when it is implemented.

### Priority 0: needed for the MVP

| Feature | Reference |
| --- | --- |
| Message format, queries and responses over UDP | RFC 1034, RFC 1035 |
| TCP, including fallback when a UDP answer is truncated | RFC 7766 |
| EDNS(0), with a UDP payload size that avoids fragmentation | RFC 6891 |
| Forwarding with the client's question unchanged, and correct handling of response codes | RFC 1035 |
| Caching, including negative answers | RFC 2308 |
| Case-insensitive names | RFC 4343 |
| Local records: A, AAAA, CNAME, PTR, TXT, MX, SRV | RFC 1035, RFC 3596, RFC 2782 |
| Wildcards in custom zones | [0010](0010-dns-engine.md) |
| Minimal answers to ANY queries | RFC 8482 |
| Special-use names answered locally and never forwarded: `localhost`, `invalid`, `test`, `local`, `onion` | RFC 6761, RFC 6762, RFC 7686 |
| Reverse zones for private addresses not sent to public upstreams, unless a routing rule sends them to a local server | RFC 6303 |
| `home.arpa` not forwarded, unless a routing rule sends it to a local server | RFC 8375 |
| `resolver.arpa` not forwarded, so that clients do not switch to the upstream's encrypted resolver | RFC 9462 |
| A made-up start-of-authority record on negative answers from custom zones, so that clients cache them | RFC 2308 |
| One outcome per name and client across A, AAAA, HTTPS and SVCB | [0010](0010-dns-engine.md) |
| Unknown record types passed through untouched | RFC 3597 |
| Blocked answers, with an Extended DNS Error saying so | RFC 8914 |
| Refusing clients outside the allowed networks | |

### Priority 1: needed for v1

| Feature | Reference |
| --- | --- |
| Upstream DNS over TLS | RFC 7858 |
| Upstream DNS over HTTPS | RFC 8484 |
| Serving stale answers when upstreams fail | RFC 8767 |
| HTTPS and SVCB records passed through and filtered like others | RFC 9460 |
| CNAME targets checked against blocklists | [0010](0010-dns-engine.md) |
| DNSSEC records passed through when the client asks, trusting the upstream's validation | RFC 4035, RFC 6840 |
| Routing rules by domain, including reverse zones sent to the router | [0010](0010-dns-engine.md) |
| The canary names that tell browsers and operating systems not to bypass the local resolver | Mozilla's `use-application-dns.net`, Apple's iCloud Private Relay names |
| Removing EDNS Client Subnet before forwarding | RFC 7871 |
| TCP connection reuse and idle timeouts | RFC 7766, RFC 7828 |
| Rate limiting per client | |
| Optional dropping of upstream answers that contain private addresses | DNS rebinding protection |

### Priority 2: v2 to v3

| Feature | Reference |
| --- | --- |
| Serving DNS over TLS, in v2 | RFC 7858 |
| DNS cookies | RFC 7873 |
| Padding of queries to encrypted upstreams | RFC 7830, RFC 8467 |
| Prefetching of popular names before they expire | |
| More local record types: CAA, NS, HTTPS | RFC 8659, RFC 9460 |

### Priority 3: v4

| Feature | Reference |
| --- | --- |
| Serving DNS over HTTPS | RFC 8484 |
| Discovery of our own encrypted resolver | RFC 9462, RFC 9463 |
| Local DNSSEC validation | RFC 4033, RFC 4034, RFC 4035 |
| DNS64 | RFC 6147 |

### Later, or only on demand

| Feature | Reference |
| --- | --- |
| DNS over QUIC, which needs another library | RFC 9250 |
| Full recursion from the root servers | |
| Query name minimisation, which only applies with recursion | RFC 9156 |
| Oblivious DoH | RFC 9230 |

### Not planned

| Feature | Reference | Reason |
| --- | --- | --- |
| Zone transfers | RFC 5936, RFC 1995 | Clustering replaces them |
| Dynamic updates | RFC 2136 | Records are managed through the API |
| NOTIFY | RFC 1996 | As above |
| Public authoritative service | | Out of scope |
| Multicast DNS and DNS-SD | RFC 6762, RFC 6763 | A different protocol on a different port |

### Testing

Each supported item gets at least one test that runs without the internet, against a fake upstream on
loopback. A table in `docs/dev-doc/` records which items are implemented and tested, and is updated
with the code.

## Alternatives

- **Implement what the library supports and document nothing.** Behaviour would then change with
  library versions, and nobody could say what is supported.
- **DNSSEC validation first.** It protects against a forged answer between minidns and its upstream.
  Encrypted transport to a validating upstream covers most of that risk at much lower cost.

## Open questions

1. Is trusting the upstream for DNSSEC enough until priority 3?
2. Where does the certificate for serving DoT come from? Android's "Private DNS" with a hostname refuses
   a certificate that does not match it or that the device does not trust.
3. Should EDNS Client Subnet be removed by default, or passed on when a rule says so?
4. Is DNS64 needed at all for the intended users?
5. Should there be a mode that answers blocked AAAA or HTTPS queries differently, to work around
   clients that retry aggressively?
