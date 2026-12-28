# How other DNS servers query their upstreams, and DNS rate limits

- Date: 2026-12-28
- Related: [RFC 0010](../rfc/0010-dns-engine.md)

## Question

How do CoreDNS, AdGuard Home, Technitium DNS Server, dnsmasq (with Pi-hole) and Kea send a query to
an upstream server: how often, how far apart, over UDP or TCP, and what happens on failure?

Which rate limits apply to DNS, per client and on queries to upstreams, in those servers, in public
resolvers, at ISPs, and in TP-Link Omada and Ubiquiti UniFi gateways?

## Conclusions

- None of the four DNS servers falls back to TCP because UDP timed out. TCP follows truncation or an
  invalid reply, a client that used TCP, or configuration.
- Three of them resend an unanswered UDP query themselves. CoreDNS moves to the next upstream after
  2 s, AdGuard Home resends to the same one after 10 s, and Technitium resends every 2 s, 3 sends in
  all.
- By default dnsmasq and Pi-hole resend nothing and wait for the client to retry. With DNSSEC
  validation on, they resend after 1, 3 and 7 s.
- Only dnsmasq's optional resend uses backoff (doubling). The others use fixed intervals.
- Querying two upstreams at once is the default only in Technitium. dnsmasq does it periodically, to
  find the fastest server. AdGuard Home has it as an option, and CoreDNS does not have it.
- A truncated reply is retried over TCP by AdGuard Home and Technitium. CoreDNS and dnsmasq pass it
  to the client by default.
- Kea is a DHCP server, not a DNS server or resolver.
- Three of the servers limit clients by default: AdGuard Home (20 per second per /24, UDP only),
  Technitium (600 per minute per IPv4 address) and Pi-hole (1000 per minute per address). CoreDNS
  and dnsmasq do not.
- None of the five was found to limit the rate of queries to upstreams. They only cap queries in
  progress, and CoreDNS does so only if configured.
- Of the public resolvers checked, only Google publishes a fixed rate: 1500 per second per address.
  Quad9 asks to be contacted above 500 per second.
- No reliable typical limit for ISPs was found. Nor was a DNS-specific limit found for Omada, and
  Ubiquiti's own pages could not be read.

## Method

Source was read at the latest stable release, and nothing was compiled or run. Dates are commit
dates.

| Project | Version | Commit | Date |
| --- | --- | --- | --- |
| CoreDNS | v1.15.0 | `a6fde3fe339c` | 2026-10-20 |
| AdGuard Home | v1.0.3 | `7c3f460f9227` | 2026-12-21 |
| dnsproxy, [pinned by AdGuard Home][a-pin] | v0.87.1 | `ca821e3fcaf2` | 2026-12-07 |
| `miekg/dns`, [used by AdGuard Home][a-pinm] | v1.1.74 | `5cb3c6e994c2` | 2026-12-02 |
| Technitium DnsServer | v15.6.2 | `0dd592aad21e` | 2026-10-17 |
| TechnitiumLibrary | dns-server-v15.6.2 | `4a5a530ac6c4` | 2026-10-17 |
| dnsmasq | v2.93 | `3ff66da573a7` | 2026-06-04 |
| Pi-hole FTL | v6.9.1 | `c7990ff1a866` | 2026-12-20 |
| Kea | 3.2.1 | `1737462bc792` | 2026-09-28 |

Kea 3.3.x exists, but was taken to be a development series and not used. "Send" means one UDP
packet, so "3 sends" is one query and two repeats.

For the rate limits, resolver software was read at the versions named in that section, and the
CoreDNS `rrl` plugin at commit `ac1135e077ba` (2025-09-15). Omada, UniFi and the public resolvers
are closed services or firmware, so their documentation was read instead. No resolver was measured
or load-tested.

## Comparison

Defaults, for plain DNS to silent upstreams. Links to the source are in the sections below.

| | CoreDNS | AdGuard Home | Technitium, forwarding | dnsmasq | Pi-hole |
| --- | --- | --- | --- | --- | --- |
| UDP sends | At most 2 per upstream, starting within 5 s | 2 per upstream | 3 per upstream | 1; 4 with DNSSEC | As dnsmasq |
| Wait before the next send | 2 s | 10 s | 2 s | None; 1, 2, 4 s with DNSSEC | As dnsmasq |
| Next send goes to | Next upstream | Same, then next | Same, then next | Same, or all if first sent to all | As dnsmasq |
| Upstreams at once | 1 | 1 | 2 | 1; all every 20 s or about 50 queries | 1; all every 600 s or about 1000 queries |
| Selection | Random | Weighted random by latency | Lowest latency, 5% random | Last to answer first | As dnsmasq |
| UDP truncated | Passed to client | TCP, same upstream | TCP, same upstream | Passed to client | As dnsmasq |
| SERVFAIL from upstream | Passed to client | Passed to client | Next upstream | Resent to all | As dnsmasq |
| EDNS size sent | Client's own | Client's own, or 2048 | 1232 | 1232 | 1232 |
| Active health check | Every 0.5 s after a failure | No | No | No | No |
| Two silent upstreams: client gets | SERVFAIL at 6 s | SERVFAIL at 40 s | SERVFAIL at 2 s | No reply | No reply |

## CoreDNS

The `forward` plugin. Option names are Corefile properties.

**UDP.** One send per attempt, then the next upstream in the list. The loop runs while [less than 5
s has passed][c-loop] ([fixed][c-5s]) and fewer than [2 attempts per upstream][c-2x] have [been
made][c-cap] (`max_connect_attempts`). There is no pause between attempts and no parallel query.
With one upstream, the second attempt goes to the same server.

**TCP.** The upstream query uses [the client's protocol][c-proto], unless `force_tcp` or
`prefer_udp` is set. A truncated reply is retried over TCP [only with `prefer_udp`][c-tc]. A UDP
reply that overflows the buffer is turned into [an empty reply with TC set][c-ovf].

**Numbers**

| Setting | Default | Option |
| --- | --- | --- |
| Read timeout, per attempt | [2 s][c-read] | `read_timeout` |
| Write timeout | [2 s][c-write] | None |
| Dial timeout | [1 to 30 s][c-dial], [twice the average dial time][c-avg], [first value 30 s][c-dial0] | None |
| Idle connection expiry, UDP and TCP | [10 s][c-exp] | `expire` |
| Idle connections kept | [Unlimited][c-idle] | `max_idle_conns` |
| UDP receive buffer | [Client's EDNS size, at least 512 bytes][c-buf] | None |
| Upstreams | [At most 15][c-max] | None |

**Selection and health.** The default policy is [random][c-new]; `round_robin` and `sequential` are
the others (`policy`). A failed exchange [starts a health check][c-hc], which repeats every [0.5
s][c-hci] (`health_check`) [until it succeeds][c-probe], with a [1 s read timeout][c-hct]. An
upstream is down when it has [more than][c-down] [2][c-new] failed checks (`max_fails`), so on the
third. If all are down, [a random one is tried][c-broken], unless `failfast_all_unhealthy_upstreams`
is set.

**Bad replies.** SERVFAIL and REFUSED go to the client, unless listed in [`failover`][c-fo]. A UDP
reply with the wrong ID is [ignored, and reading continues][c-id]. A reply with the wrong question
makes the client get [FORMERR][c-match].

**Worst case.** The 5 s limit is only checked between attempts, so the last one can run past it.

- One silent upstream: 2 attempts x 2 s = 4 s, then SERVFAIL.
- Two or more: attempts start at 0, 2 and 4 s, and the last ends at 6 s.
- All already marked down: [one attempt][c-one], 2 s.

## AdGuard Home

The lookup code is in dnsproxy. AdGuard Home sets the timeout, mode, DNSSEC and upstreams. Its
default upstream is [one DoH server][a-doh], so the UDP numbers apply once plain upstreams are
configured.

**UDP.** One send, then a second to the same upstream on [any network error, which includes a
timeout][a-neterr]. The second [gets a full timeout of its own][a-again]. In the default
`load_balance` mode the next upstream is tried [only after both fail][a-seq].

**TCP.** Used on the same upstream after a [truncated reply][a-tc] or a [reply with the wrong
question][a-q], or when the upstream is configured as `tcp://`. It is not used after a UDP timeout:
with no reply, [the error is returned][a-notcp].

**Numbers**

| Setting | Default | Option |
| --- | --- | --- |
| Timeout, per attempt | [10 s][a-10s] | `upstream_timeout`, minimum [1 s over the API][a-min] |
| Timeout, private reverse lookups | [1 s][a-local] | None |
| Dial timeout | [Same value, counted separately][a-dial] | `upstream_timeout` |
| EDNS size, if the client sent no EDNS | [2048 bytes][a-2048], if [the cache][a-do] and [DNSSEC][a-dnssec] are on, as by default | None |
| Plain connection reuse | [None][a-close] | None |
| DoH idle connection expiry | [5 min][a-dohidle] | None |
| DoH attempts | [1, or up to 3 with an existing client][a-dohtry] | None |

**Selection and failover.** `upstream_mode` is [`load_balance`][a-mode] by default: weighted random,
where the weight is [1 / average response time][a-weight]. A failure [counts as 10 s][a-pen],
whatever the configured timeout. An upstream with no history has weight 1, far above any measured
one, as averages are [in microseconds][a-us]. `parallel` queries [all upstreams at once][a-par].
`fastest_addr` also queries all, then [connects to the returned addresses][a-fast] for up to [1
s][a-fastt] (`fastest_timeout`). There are no health checks. If all fail, [the `fallback_dns`
servers][a-fb] are queried in parallel; there are [none by default][a-nofb].

**Bad replies.** In `load_balance` mode any valid reply ends the search, so SERVFAIL and REFUSED [go
to the client][a-seq] without trying another upstream. In `parallel` mode [SERVFAIL is held
back][a-psf] while others may still answer. A UDP reply with the wrong ID is [ignored][a-id].

**Worst case**, for plain upstreams and no fallback, before the client gets [SERVFAIL][a-sf]:

- One silent upstream: 2 sends x 10 s = 20 s.
- Two: 2 x 20 s = 40 s. In `parallel` mode: 20 s.
- `fallback_dns` servers that are also silent add 20 s.

## Technitium DNS Server

With no forwarders configured, it [resolves recursively from the root servers][t-rec]. Both modes
use the same client code with different numbers.

**UDP.** The query is resent to the same server at a [fixed interval][t-loop]; a backoff parameter
exists, but the DNS client [passes `false`][t-nobackoff]. "Retries" is [the total number of
sends][t-loop], not extra ones. After that, the [next server][t-next] is tried. If DNSSEC validation
is off, a timed-out server is [tried again without EDNS][t-noedns], which doubles its time.
Validation is [on by default][t-dnssec].

**TCP.** Used on the same server after a [truncated reply][t-tc], an [oversized reply][t-size] or a
[reply that fails validation][t-val]. Not used after a UDP timeout.

**Numbers**

| Setting | Forwarding | Recursive | Range in the web UI |
| --- | --- | --- | --- |
| Sends per server | [3][t-fr] | [2][t-rr] | [1-10][t-u1] |
| Interval | [2000 ms][t-ft] | [1500 ms][t-rt] | [1000-10000 ms][t-u2] |
| Servers at once | [2][t-fc] | [2][t-rc] | [1-10][t-u3] and [1-4][t-u4] |
| Time limit per lookup | See below | [60 s][t-60] | None |

The options are "Forwarder" and "Resolver" followed by "Retries", "Timeout" and "Concurrency". For
both modes:

- The client gets SERVFAIL after [2000 ms][t-client] ("Client Timeout"), while the lookup [continues
  in the background][t-bg].
- With serve stale [on, as by default][t-stale], an expired answer is sent after [1800 ms][t-1800].
- The EDNS size is [1232 bytes][t-edns] ([constant][t-ednsc]) ("EDNS UDP Payload Size").
- TCP connects in at most [30 s][t-30], but each attempt [stops waiting after the
  interval][t-tcpwait].
- TCP connections are reused. They close after [120 s without data][t-120], and unused ones are
  cleaned up every [15 min][t-15m].

**Selection and failover.** Concurrent forwarding is [on by default][t-conc]. If there are more
forwarders than "Concurrency", they are [sorted by average response time][t-sort], and [5% of
lookups][t-eps] use a random order. With it off, forwarders are tried [one by one in order][t-seqf].
There are no health checks: failures [add a penalty][t-pen] to the average.

**Bad replies.** SERVFAIL and REFUSED [move on to the next server][t-rcode]. If none answers in
time, the client gets [SERVFAIL][t-allfail]. A reply with the wrong question is [ignored][t-ignore],
and waiting continues. The right question with the wrong ID is [treated as spoofing][t-spoof], and
the query is repeated over TCP.

**Worst case**

- Client: SERVFAIL at 2 s in both modes. When forwarding, that is also when the second send is due,
  so by default the later sends only help a client that asks again.
- Background, two silent forwarders: 3 sends x 2 s = 6 s, both at once. The [overall limit][t-delay]
  is 2 s x 3 x (2 forwarders / 2 at once) x 2 = 12 s.
- Background, recursive: 2 sends x 1.5 s = 3 s per server, up to 60 s in all.

## dnsmasq

**UDP.** By default there is one send and [no timer][d-off]. A repeat from the same client, with the
same ID and port, is [sent to all servers][d-client]. The same question from another client within
[2 s][d-2s] waits for the first answer instead of being sent.

`--fast-dns-retry` turns on a timer. It is [on by default with `--dnssec`][d-dnssec]. The first
delay is [1000 ms][d-1000], and it [doubles each time][d-double]. Resending stops [10 s after the
query arrived][d-stop]. The delays of 1, 2 and 4 s give sends at 0, 1, 3 and 7 s; the next would be
at 15 s. They go to [the same server][d-same], or to all if the first send did.

**TCP.** Used for clients that use TCP, [trying each server in turn][d-tcploop]. A truncated UDP
reply is [passed to the client][d-tc]. With `--dnssec`, dnsmasq [repeats it over TCP
itself][d-tcsec], unless the client asked for DNSSEC records.

**Numbers**

| Setting | Default | Option |
| --- | --- | --- |
| UDP query lifetime | [10 s][d-10], removed at the latest [after 40 s][d-40] | None |
| TCP connect and send timeout | [5 s][d-5] | None |
| TCP receive timeout | [10 s][d-rcv] | None |
| EDNS size | [1232 bytes][d-edns] | `--edns-packet-max` |
| Queries in progress | [150][d-150] per server group | `--dns-forward-max` |

An upstream TCP connection is kept only [while its client's connection is open][d-tcpclose].

**Selection and failover.** Queries go to the [last server that answered][d-last]. After [about 50
queries or 20 s][d-test], or if none is known to work, one query is [sent to all][d-all]. The [first
to answer][d-first] becomes the preferred one. `--all-servers` always sends to all, and
`--strict-order` uses the configured order. There are no health checks.

**Bad replies.** SERVFAIL or REFUSED from a single server makes dnsmasq [resend to all
servers][d-sf], once (with `--strict-order`, to the next one). If the query had already gone to all,
REFUSED [waits for the others][d-ref], but SERVFAIL is passed on at once. A UDP reply whose ID or
question does not match is [ignored][d-id].

**Worst case.** Over UDP, silent servers mean the client [never gets a reply][d-never]: expired
queries are deleted. Over TCP, each server costs 5 s if it does not accept the connection, or 10 s
if it accepts and then stays silent.

### Pi-hole

FTL embeds a [development version after 2.93][p-ver]. What differs here:

- All servers are queried every [600 s or about 1000 queries][p-test], instead of 20 s or 50. The
  current dnsmasq `master` (`457b402e9558`, 2026-12-16) still has 20 and 50, so this is Pi-hole's
  own change.
- Outgoing UDP sockets with random ports are [connected][p-conn] to the server. That normally lets
  the kernel report an unreachable port, but how FTL uses such an error was not traced.
- DNSSEC is [off by default][p-dnssec] (`dns.dnssec`), so the timer is too. FTL [writes
  `dnssec`][p-wr] to its dnsmasq configuration when it is on, and does not write any of the other
  options above. They can be added with [`misc.dnsmasq_lines`][p-lines].

The timeouts and EDNS size are [the same][p-same], and so is the [resend delay][p-retry].

## Kea

Kea is [DHCP software][k-intro]: DHCPv4 and DHCPv6 servers, and `kea-dhcp-ddns` (D2), which sends
[DNS updates][k-d2] to authoritative servers. It does not answer or forward DNS queries. For updates
only:

- [UDP only][k-udp]; TCP is rejected as not implemented.
- [500 ms][k-500] per attempt (`dns-server-timeout`), and [3 attempts][k-3] per server with [no
  added delay][k-retry], so 1.5 s. Then the [next server in the list][k-next].
- Any rcode other than the expected ones [ends the update][k-rcode] without trying another server.
- A constant of [100 ms][k-100] called the default timeout is not used anywhere.

## Rate limits

Two different things are kept apart here: a **rate** (queries per time) and a **cap on queries in
progress**, which limits how many can wait for an answer at once. "To upstreams" means queries the
server sends out.

### Servers and gateways

| | Per-client rate, default | Supported | Over the limit | Rate to upstreams | Cap in progress, default |
| --- | --- | --- | --- | --- | --- |
| CoreDNS | None built in | External `rrl` plugin | `rrl`: dropped | None found | [Off][r-cc] |
| AdGuard Home | [20 per s][r-a20] per IPv4 /24 or IPv6 /56, UDP only | 0 (off) and up; any prefix length | [Dropped][r-adrop] | None found | [300][r-a300], all clients together |
| Technitium | [600 per min per IPv4 address][r-t4], averaged over 5 min; more below | 0 (off) and up; any prefix length | UDP: half truncated, half dropped | None found | [100 per CPU core][r-t100] |
| dnsmasq | None | None | - | None found | [150][d-150] per server group |
| Pi-hole | [1000][r-p1000] per [60 s][r-p60] per IP | 0 (off) and up | [REFUSED][r-pref] | None found | [150][r-p150] per server group |
| Omada ER605, ER7206 | No DNS limit documented | General UDP flood limit, 100-99999 packets per s | Dropped | None documented | Not documented |
| UniFi gateways | No vendor statement could be read | Unknown | Unknown | Unknown | Unknown |

**CoreDNS.** There is no rate limit among the built-in plugins. The [`rrl`][r-rrl] plugin is listed
on the CoreDNS site but must be compiled in. It limits responses (`responses-per-second`) and
requests (`requests-per-second`), and [both default to 0][r-rrlq], which is off. It groups clients
by [IPv4 /24 and IPv6 /56][r-rrlp], and its response limits do not apply to TCP. For upstreams,
`max_concurrent` in `forward` caps queries in progress. It is [any number from 0][r-ccset], where 0
is off, and queries over it get [REFUSED][r-cc].

**AdGuard Home**

- `ratelimit` is per second, and [0 turns it off][r-aoff]. It counts a whole [/24 or /56][r-asub]
  together, so by default all clients in one home subnet share the 20.
- The prefix lengths can be [0 to 32 and 0 to 128][r-alen] (`ratelimit_subnet_len_ipv4` and
  `ratelimit_subnet_len_ipv6`).
- It applies [only to plain UDP][r-adrop]. TCP, DoT, DoH and DoQ are not limited.
- Only addresses in [`ratelimit_whitelist`][r-awl] are exempt. Localhost is not exempt by itself.
- `max_goroutines` caps requests in progress (other than DoH), and [0 turns it off][r-a0]. Over it,
  new UDP queries [wait][r-await] instead of being refused.

**Technitium**

- The limits are queries per minute ("QPM"), with separate but equal defaults for UDP and for
  TCP-based protocols: [600 for an IPv4 address and 6000 for a /24][r-t4]; [600 for an IPv6 address,
  1200 for a /64 and 6000 for a /56][r-t6]. Reaching any one of them is enough.
- They compare the [average][r-tavg] over [5 minutes][r-t5] (settable from [1 to 60][r-t60]), so a
  short burst can pass. 600 per minute is an average of 10 per second.
- Over the limit, [50%][r-t50] of UDP queries get a truncated reply and the rest are
  [dropped][r-tudp]. TCP connections are [closed][r-ttcp], and DoH gets [HTTP 429][r-t429].
- [Loopback addresses are exempt][r-tlo], as are networks in the bypass list.
- `maxConcurrentResolutionsPerCore` caps lookups in progress, with a [minimum of 1][r-tmin].

**dnsmasq.** Neither the manual nor the code has a query rate limit. `--dns-forward-max` caps
queries in progress; over it, a new query is [answered with REFUSED][r-dref]. No maximum is
[checked][r-dset].

**Pi-hole**

- `dns.rateLimit.count` and `dns.rateLimit.interval` (seconds) are both whole numbers. The setting's
  help says to set both to 0 to turn it off; in the code, [a count of 0][r-poff] is enough.
- A limited client stays blocked until the end of the interval, and for another one if it [sent more
  than the limit][r-pstay] while blocked.
- The check does not look at the protocol, so UDP and TCP count together. Localhost is counted,
  unless [`dns.ignoreLocalhost`][r-plocal] is on, and it is off by default.

**TP-Link Omada.** No DNS-specific limit was found in the vendor documents read, to clients or to
upstreams. These general features could affect DNS:

- **Flood Defense** can limit all UDP packets, in total ("Multi-connections UDP Flood") or per
  source ("Stationary source UDP Flood"). For the ER605 v2, the [2022 user guide][r-oug] (page 104)
  says all of these are off by default and accept 100 to 99999. Its screenshot shows 12000 and 6000
  packets per second in the greyed-out fields. The [2022 guide for the ER605 and ER7206][r-oug2]
  says the same about the default.
- The [Omada Controller 6.0 guide][r-oc6] describes the same limits without giving defaults. A
  [third-party walkthrough][r-oblog] from 2021 suggests they were on by default in the controller,
  so the default may differ between standalone and controller mode.
- **Session Limit** caps sessions per source. It has to be enabled, and rules have to be added.
- The [DNS Proxy guide][r-odns] mentions a DNS cache, but no limits.

**Ubiquiti UniFi.** The vendor's help pages returned a bot check and its release notes did not load
as text, so nothing here comes from Ubiquiti. In a [NextDNS forum thread][r-unext], a user and
NextDNS staff describe dnsmasq as the resolver in UniFi OS on a UDM Pro. If it runs with stock
settings, the dnsmasq row above would apply, but that is an inference and no gateway's configuration
was seen.

### Public resolvers

All pages were read on 2026-12-28. "No published limit found" does not mean that there is no limit.

| Resolver | Published per-client limit | Over the limit |
| --- | --- | --- |
| Google | [1500 per s][r-g] per IPv4 address or IPv6 /64; can be raised on request | [Dropped][r-gsec]; REFUSED on request, for clients with a raised limit |
| Quad9 | No limit found. Asks to be contacted [above 500 per s][r-q9] from one address | Not stated |
| Cloudflare 1.1.1.1 | No number found. Typical use ["should not encounter any rate limiting"][r-cf] | Not stated |
| AdGuard DNS | [Has a limit][r-ag], but gives no number. Team and Enterprise plans can ask for more | Not stated |
| NextDNS | No rate found. The free plan has [300,000 queries per month][r-nx] | Not stated on that page |
| Alibaba (free) | [Not a fixed number][r-ali]; adjusts the queries in progress per address | Slower or failed replies |
| OpenDNS, Control D | No published limit found | - |

- **Protocols:** Google also has separate limits on [bandwidth and amplification][r-gsec] for UDP,
  where it may drop queries or send a truncated reply. No page read gives different rates for UDP,
  TCP and DoH.
- **Cloudflare** says it may limit many queries from one address, and high rates of uncacheable
  replies such as SERVFAIL for one domain. A [2023 paper][r-zdns] says its resolver "does not rate
  limit clients". That is a third-party statement, based on a 2019 forum thread.

### ISP resolvers

There is no reliable typical number. No ISP was found that publishes a limit for its customers'
resolver, after a few web searches in English. In a [2016 mailing list reply][r-oarc], a PowerDNS
developer wrote that per-customer limits were "not prevailing", but that several very large
providers used dnsdist for them and many used their own iptables scripts. That is one opinion, and
it is ten years old.

The closest published number found is from a hosting provider: Akamai's cloud (Linode) allows its
customers [7500 queries per 5 s][r-ak] per address and drops the rest.

These are **software defaults, not ISP practice**. An operator may change any of them:

| Software | Per-client rate, default | To upstream servers, default | Other caps in progress, default |
| --- | --- | --- | --- |
| BIND 9.20.32 | [Off][r-brrl] (`rate-limit`) | [No cap][r-bf] per server or zone | [1000 recursive clients][r-brc] |
| Unbound 1.26.3 | [Off][r-u] (`ip-ratelimit`) | [Off][r-uz] (`ratelimit`, per zone) | [1000 waiting replies per address][r-uw] |
| PowerDNS Recursor 5.4.9 | No setting found | [Pauses repeats][r-pdt] of failing queries | [2048 lookups per thread][r-pdm] |
| dnsdist 2.1.4 | None until [a rule is added][r-dd] | Not checked | Not checked |
| Knot Resolver 6.5.1 | [Off][r-k] (`rate-limiting`) | Not checked | Not checked |

## Where documentation and code differ

- **CoreDNS:** the README says the read timeout is ["static at 2s"][c-doc1], but `read_timeout` sets
  it. It also says `max_fails` checks [are needed][c-doc2] to mark an upstream as down, but the code
  needs one more.
- **AdGuard Home:** the [wiki][a-wiki] (read 2026-12-28) gives 10 s as the timeout for querying
  upstream servers. In the code this is per attempt, and there are two. It also describes
  `ratelimit` as the queries per second that the server handles, but the code counts each client
  subnet, over UDP only.
- **Technitium:** the API documentation gives [4000 ms][t-doc] as the initial client timeout. The
  code and the [web UI][t-ui] say 2000 ms.
- **Pi-hole:** the help text says to set both rate limit values to 0 to turn it off. In the code a
  count of 0 is enough.
- **dnsmasq:** the manual gives the maximum number of TCP connections as [20][d-doc]. The code has
  [30][d-30].

## From reading the source, not tested

All of the timings are derived from the code. These also depend on how parts interact:

- CoreDNS's dial timeout can exceed its 5 s limit for plain TCP. A first TCP connection to a server
  that drops packets could take up to 30 s.
- dnsmasq with `--strict-order` appears to send [no reply][d-strict] when the last server returns
  SERVFAIL or REFUSED.
- dnsmasq's 5 s connect limit relies on Linux applying the socket send timeout to connecting.
- An error such as "port unreachable" ends an attempt early, so the worst cases are for silent
  servers.

## Not verified

- Behaviour under load, packet loss or on real networks.
- The full recursive algorithm in Technitium. Only its sending, timeouts and server order were read.
- DNS over QUIC, DNSCrypt and proxies, and most details of DoT and DoH.
- What packagers or Docker images change in the defaults.
- Rate limits in UniFi gateways. The Ubiquiti pages found could not be read.
- Omada limits in current firmware or controller versions. The defaults come from 2022 guides, and
  the screenshot values may be examples.
- Limits that public resolvers and ISPs apply without publishing them. The Cisco (OpenDNS) and
  Cloudflare forum pages found were blocked by a bot check.
- That the dnsmasq links open at the right line. The lines were checked in a clone instead.

## How minidns differs today

At commit `7d97141`, with `codeberg.org/miekg/dns` v0.6.158:

- It sends [one UDP query][m-udp] to [one server picked at random][m-rand], and never resends or
  tries the other server. All four DNS servers can use another configured server, though dnsmasq
  needs a client retry, an error reply or its periodic query to all.
- It repeats a truncated reply [over TCP][m-tc] on the same server, as AdGuard Home and Technitium
  do.
- It waits [2 s][m-2s] for a reply, as CoreDNS does. It connects within [5 s][m-5s], and sets [no
  overall limit][m-ctx] of its own.
- It sends an EDNS size of [1232][m-1232], as Technitium and dnsmasq do.
- Any reply code other than success is [an error][m-rcode], including SERVFAIL, with no second
  server.
- The first reply with the wrong ID [ends the lookup][m-id]. The others keep waiting, or in
  Technitium's case switch to TCP. The question in the reply is not compared; all four others
  compare it.
- It asks for A and then AAAA [in sequence][m-seq], and fails if either fails. With a silent server
  the first query fails, so the lookup ends after 2 s. If only the second gets no reply, it is under
  4 s.

## Sources

Links in the text go to the exact lines, at the versions listed under Method. Links to
minidns are to the current files, so their lines can move. The dnsmasq site asks visitors to log in,
with details shown on the page. Its links name the file, commit and first line cited, which also
work in a clone of <https://thekelleys.org.uk/git/dnsmasq.git>. The projects:

- <https://github.com/coredns/coredns>
- <https://github.com/AdguardTeam/AdGuardHome> and <https://github.com/AdguardTeam/dnsproxy>
- <https://github.com/TechnitiumSoftware/DnsServer> and
  <https://github.com/TechnitiumSoftware/TechnitiumLibrary>
- <https://thekelleys.org.uk/dnsmasq/doc.html> and <https://github.com/pi-hole/FTL>
- <https://gitlab.isc.org/isc-projects/kea> and <https://gitlab.isc.org/isc-projects/bind9>
- <https://github.com/NLnetLabs/unbound>, <https://github.com/PowerDNS/pdns> and
  <https://gitlab.nic.cz/knot/knot-resolver>
- <https://github.com/coredns/rrl>

[a-pin]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/go.mod#L7
[a-pinm]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/go.mod#L33
[c-loop]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L154-L159
[c-5s]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L364
[c-2x]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L35
[c-cap]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L139-L142
[c-proto]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/connect.go#L140-L149
[c-tc]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L208-L212
[c-ovf]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/connect.go#L214-L224
[c-read]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L33
[c-write]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/connect.go#L189
[c-dial]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/persistent.go#L183-L184
[c-avg]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/connect.go#L39-L41
[c-dial0]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/persistent.go#L40
[c-exp]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L32
[c-idle]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/README.md?plain=1#L88-L89
[c-buf]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/connect.go#L187
[c-max]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/setup.go#L527
[c-new]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L85
[c-hc]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L234-L237
[c-hci]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L34
[c-probe]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/up/up.go#L43-L62
[c-hct]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/health.go#L273-L277
[c-down]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/proxy.go#L139-L147
[c-broken]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L163-L178
[c-fo]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L262-L270
[c-id]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/pkg/proxy/connect.go#L205-L239
[c-match]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L252-L260
[c-one]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L246-L250
[a-doh]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/dnsforward/dnsforward.go#L49-L51
[a-neterr]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/plain.go#L172-L178
[a-again]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/plain.go#L127-L142
[a-seq]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/exchange.go#L37-L72
[a-tc]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/plain.go#L211-L220
[a-q]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/plain.go#L201-L210
[a-notcp]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/plain.go#L196-L199
[a-10s]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/dnsforward/dnsforward.go#L41
[a-min]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/dnsforward/http.go#L566
[a-local]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/dnsforward/dnsforward.go#L46
[a-dial]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/plain.go#L117-L121
[a-2048]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/proxy.go#L904-L908
[a-do]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/proxy.go#L933-L942
[a-dnssec]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/home/config.go#L199
[a-close]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/plain.go#L125
[a-dohidle]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/doh.go#L37
[a-dohtry]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/doh.go#L154-L188
[a-mode]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/home/config.go#L175
[a-weight]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/exchange.go#L131-L150
[a-pen]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/exchange.go#L64-L66
[a-us]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/exchange.go#L113-L126
[a-par]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/parallel.go#L48-L58
[a-fast]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/internal/fastip/fastest.go#L94-L120
[a-fastt]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/home/config.go#L46
[a-fb]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/proxy.go#L830-L845
[a-nofb]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/dnsforward/dnsforward.go#L726-L731
[a-psf]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/upstream/parallel.go#L83-L96
[a-id]: https://github.com/miekg/dns/blob/v1.1.74/client.go#L230-L238
[a-sf]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/proxy.go#L867-L879
[t-rec]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L5459-L5473
[t-loop]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/SocketExtensions.cs#L111-L133
[t-nobackoff]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/ClientConnection/UdpClientConnection.cs#L330
[t-next]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L4543-L4573
[t-noedns]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L4834-L4851
[t-dnssec]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L161
[t-tc]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L4662-L4677
[t-size]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L4806-L4822
[t-val]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L4856-L4873
[t-fr]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L262
[t-rr]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L239
[t-u1]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/www/index.html#L2337
[t-ft]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L263
[t-rt]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L240
[t-u2]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/www/index.html#L2346
[t-fc]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L264
[t-rc]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L241
[t-u3]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/www/index.html#L2319
[t-u4]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/www/index.html#L1894
[t-60]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L114
[t-client]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L188
[t-bg]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L5026-L5092
[t-stale]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L245
[t-1800]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L112
[t-edns]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L160
[t-ednsc]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsDatagram.cs#L67
[t-30]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/ClientConnection/TcpClientConnection.cs#L190-L193
[t-tcpwait]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/ClientConnection/TcpClientConnection.cs#L303-L383
[t-120]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/ClientConnection/TcpClientConnection.cs#L38
[t-15m]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/ClientConnection/DnsClientConnection.cs#L48
[t-conc]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L261
[t-sort]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L4523-L4536
[t-eps]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L2747-L2754
[t-seqf]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L5370-L5380
[t-pen]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/NameServerMetadata.cs#L92-L101
[t-rcode]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L4759-L4797
[t-allfail]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L5090-L5092
[t-ignore]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/ClientConnection/UdpClientConnection.cs#L308-L316
[t-spoof]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/ClientConnection/DnsClientConnection.cs#L360-L361
[t-delay]: https://github.com/TechnitiumSoftware/TechnitiumLibrary/blob/dns-server-v15.6.2/TechnitiumLibrary.Net/Dns/DnsClient.cs#L4962
[d-off]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l633
[d-client]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l482
[d-2s]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l318
[d-dnssec]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/option.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l6115
[d-1000]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/config.h;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l69
[d-double]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l663
[d-stop]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l638
[d-same]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l486
[d-tcploop]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l2066
[d-tc]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l791
[d-tcsec]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l911
[d-10]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/config.h;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l31
[d-40]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l3163
[d-5]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/config.h;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l21
[d-rcv]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l2114
[d-edns]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/config.h;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l23
[d-150]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/config.h;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l17
[d-tcpclose]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/dnsmasq.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l2197
[d-last]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l435
[d-test]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l427
[d-all]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l567
[d-first]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l1226
[d-sf]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l1255
[d-ref]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l1270
[d-id]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l1177
[d-never]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l3163
[p-ver]: https://github.com/pi-hole/FTL/blob/v6.9.1/CMakeLists.txt#L19
[p-test]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/dnsmasq/config.h#L33-L34
[p-conn]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/dnsmasq/forward.c#L3027-L3032
[p-dnssec]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/config/config.c#L578
[p-wr]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/config/dnsmasq_config.c#L517-L520
[p-lines]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/config/config.c#L1480
[p-same]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/dnsmasq/config.h#L21-L31
[p-retry]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/dnsmasq/config.h#L71
[k-intro]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/doc/sphinx/arm/intro.rst#L7-9
[k-d2]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/doc/sphinx/arm/ddns.rst#L12-20
[k-udp]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/src/lib/d2srv/dns_client.cc#L146-151
[k-500]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/src/lib/d2srv/d2_simple_parser.cc#L89
[k-3]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/src/lib/d2srv/nc_trans.h#L155
[k-retry]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/src/lib/d2srv/nc_trans.cc#L286-296
[k-next]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/src/lib/d2srv/nc_trans.cc#L483-505
[k-rcode]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/src/bin/d2/check_exists_add.cc#L216-230
[k-100]: https://gitlab.isc.org/isc-projects/kea/-/blob/Kea-3.2.1/src/lib/d2srv/nc_trans.h#L152
[c-doc1]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/README.md?plain=1#L154
[c-doc2]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/README.md?plain=1#L77-L79
[a-wiki]: https://github.com/AdguardTeam/AdGuardHome/wiki/Configuration
[t-doc]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/APIDOCS.md?plain=1#L5344
[t-ui]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/www/index.html#L1338
[d-doc]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=man/dnsmasq.8;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l2341
[d-30]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/config.h;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l18
[d-strict]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l489
[m-udp]: ../../app/internal/resolver/policy.go#L11-L17
[m-rand]: ../../app/internal/resolver/provider.go#L36-L38
[m-tc]: ../../app/internal/resolver/policy.go#L16
[m-2s]: https://codeberg.org/miekg/dns/src/tag/v0.6.158/transport.go#L30
[m-5s]: https://codeberg.org/miekg/dns/src/tag/v0.6.158/transport.go#L27
[m-ctx]: ../../app/internal/resolver/resolver.go#L57-L66
[m-1232]: ../../app/internal/resolver/resolver.go#L15
[m-rcode]: ../../app/internal/resolver/resolver.go#L95-L97
[m-id]: https://codeberg.org/miekg/dns/src/tag/v0.6.158/client.go#L215-L225
[m-seq]: ../../app/internal/resolver/resolver.go#L64-L68
[r-cc]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/forward.go#L121-L128
[r-ccset]: https://github.com/coredns/coredns/blob/v1.15.0/plugin/forward/setup.go#L438-L450
[r-rrlq]: https://github.com/coredns/rrl/blob/ac1135e077ba5cd312e96b5902280dce3eda1c30/README.md?plain=1#L68-L84
[r-rrlp]: https://github.com/coredns/rrl/blob/ac1135e077ba5cd312e96b5902280dce3eda1c30/plugins/rrl/setup.go#L35-L42
[r-a20]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/home/config.go#L193-L196
[r-adrop]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/ratelimit/ratelimit.go#L53-L57
[r-a300]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/home/config.go#L191
[r-aoff]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/dnsforward/config.go#L399-L401
[r-asub]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/ratelimit/ratelimit.go#L90-L100
[r-alen]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/dnsforward/http.go#L543-L555
[r-awl]: https://github.com/AdguardTeam/AdGuardHome/blob/v1.0.3/internal/dnsforward/config.go#L57-L58
[r-a0]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/proxy.go#L475-L481
[r-await]: https://github.com/AdguardTeam/dnsproxy/blob/v0.87.1/proxy/serverudp.go#L102-L120
[r-t4]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L169-L174
[r-t6]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L176-L182
[r-t100]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L331
[r-tavg]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L6001-L6008
[r-t5]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L184
[r-t60]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L7298-L7299
[r-t50]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L185
[r-tudp]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L1877-L1888
[r-ttcp]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L2298-L2302
[r-t429]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L2580-L2587
[r-tlo]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L5980-L5990
[r-tmin]: https://github.com/TechnitiumSoftware/DnsServer/blob/v15.6.2/DnsServerCore/Dns/DnsServer.cs#L7426-L7427
[r-p1000]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/config/config.c#L817
[r-p60]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/config/config.c#L824
[r-pref]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/dnsmasq_interface.c#L1001-L1003
[r-p150]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/dnsmasq/config.h#L17
[r-poff]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/dnsmasq_interface.c#L980-L981
[r-pstay]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/gc.c#L345-L360
[r-plocal]: https://github.com/pi-hole/FTL/blob/v6.9.1/src/config/config.c#L487-L490
[r-dref]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/forward.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l369
[r-dset]: https://thekelleys.org.uk/gitweb/?p=dnsmasq.git;a=blob;f=src/option.c;hb=3ff66da573a77c8783deca10ec8c6bba07cd85e6#l3454
[r-brrl]: https://gitlab.isc.org/isc-projects/bind9/-/blob/v9.20.32/doc/arm/reference.rst?plain=1#L5607-5613
[r-bf]: https://gitlab.isc.org/isc-projects/bind9/-/blob/v9.20.32/bin/named/config.c#L166-167
[r-brc]: https://gitlab.isc.org/isc-projects/bind9/-/blob/v9.20.32/bin/named/config.c#L101
[r-u]: https://github.com/NLnetLabs/unbound/blob/release-1.26.3/util/config_file.c#L348
[r-uz]: https://github.com/NLnetLabs/unbound/blob/release-1.26.3/util/config_file.c#L349
[r-uw]: https://github.com/NLnetLabs/unbound/blob/release-1.26.3/util/config_file.c#L323
[r-pdt]: https://github.com/PowerDNS/pdns/blob/rec-5.4.9/pdns/recursordist/docs/security.rst?plain=1#L29-L36
[r-pdm]: https://github.com/PowerDNS/pdns/blob/rec-5.4.9/pdns/recursordist/rec-rust-lib/table.py#L1591-L1597
[r-dd]: https://github.com/PowerDNS/pdns/blob/dnsdist-2.1.4/pdns/dnsdistdist/docs/rules-actions.rst?plain=1#L26
[r-k]: https://gitlab.nic.cz/knot/knot-resolver/-/blob/v6.5.1/doc/user/config-rate-limiting.rst?plain=1#L24-30
[r-rrl]: https://coredns.io/explugins/rrl/
[r-oug]: https://static.tp-link.com/upload/manual/2022/202208/20220830/1910013241_ER605(UN)2.0_UG.pdf#page=113
[r-oug2]: https://static.tp-link.com/upload/manual/2022/202203/20220331/1910013180_ER605&ER7206(UN)_UG.pdf
[r-oc6]: https://support.omadanetworks.com/en/document/111217/
[r-oblog]: https://patrickdomingues.com/2021/05/15/configure-attack-defense-with-tp-link-omada-controller/
[r-odns]: https://support.omadanetworks.com/us/document/13244/
[r-unext]: https://help.nextdns.io/t/m1yhkn1/unifi-udm-nextdns-not-resolving
[r-g]: https://developers.google.com/speed/public-dns/docs/isp
[r-gsec]: https://developers.google.com/speed/public-dns/docs/security
[r-q9]: https://docs.quad9.net/Quad9_For_Organizations/DNS_Forwarder_Best_Practices/
[r-cf]: https://developers.cloudflare.com/1.1.1.1/infrastructure/network-operators/
[r-ag]: https://adguard-dns.io/kb/private-dns/server-and-settings/rate-limit/
[r-nx]: https://nextdns.io/pricing
[r-ali]: https://www.alibabacloud.com/help/en/dns/public-dns-free-version-access-speed-limit-notification-dns
[r-zdns]: https://arxiv.org/pdf/2309.13495
[r-oarc]: https://lists.dns-oarc.net/pipermail/dns-operations/2016-October/015599.html
[r-ak]: https://techdocs.akamai.com/cloud-computing/docs/dns-resolvers
