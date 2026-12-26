# DNS library and storage: prototype measurements

- Date: 2026-12-26
- Related: [RFC 0001](../rfc/0001-core-server-design.md)

## Question

Is `codeberg.org/miekg/dns` (v2) suitable for minidns, and what do `bbolt` and SQLite without cgo cost
in binary size, memory and dependencies?

## Conclusions

- The library is suitable if it is pinned and isolated. It supports DoT and DoH, but not DoQ.
- `bbolt` suits configuration: it adds 0.26 MB and one module. SQLite adds 4.26 MB and seven modules.
- Large blocklists should not be stored in `bbolt`.

## Method

A throwaway server answered local A and CNAME records, applied a blocklist and forwarded the rest. It
was built three times with identical code apart from storage: none (a text file), `bbolt` v1.5.1, and
`modernc.org/sqlite` v1.64.0. All data was loaded into Go maps at startup. The code was not kept.

- Go 1.27.5, `miekg/dns` v0.6.158, `CGO_ENABLED=0`, `-trimpath -ldflags='-s -w'`
- Memory: `linux/arm64` in Docker on an Apple M4 Pro, 4 CPUs, `GOMAXPROCS=4`, median of 5 runs
- Names: synthetic, 26 bytes on average
- Load: 200,000 queries from 50 UDP clients, about half of them blocked

MB means 10^6 bytes.

## Measured

### Binary size and modules

| Build | linux/arm64 | darwin/arm64 | Modules linked |
| --- | --- | --- | --- |
| No database | 6.42 MB | 6.57 MB | 4 |
| `bbolt` | 6.68 MB | 6.84 MB | 5 |
| SQLite | 10.68 MB | 10.69 MB | 11 |

All builds link `miekg/dns` and `golang.org/x/{crypto,net,sys}`.

### Resident memory

| Blocked names | No database | `bbolt` | SQLite |
| --- | --- | --- | --- |
| None | 9.7 MB | 10.0 MB | 12.9 MB |
| 100,000 | 18.7 MB | 23.3 MB | 24.1 MB |
| 1,000,000 | 118.5 MB | 225.6 MB | 129.4 MB |
| 1,000,000, after the load | 198.5 MB | 303.5 MB | 205.7 MB |

- About 110 MB of the `bbolt` figure at 1M names is file-backed, nearly all of it the mapped
  database, which the kernel can reclaim. Anonymous memory was 113.6, 115.8 and 120.4 MB respectively.
- The shared blocklist map held about 86.5 MB of live heap in every build. See
  [blocklist structures](2026-12-26-002-blocklist-structures.md) for a smaller alternative.
- After a forced garbage collection following the load, resident memory fell to 115.0, 219.9 and
  121.1 MB.

### Importing 1M names, 50,000 per transaction

| Input | Backend | Time | Peak memory | File size |
| --- | --- | --- | --- | --- |
| Unsorted | `bbolt` | 2.45 s | 401 MB | 130.8 MB |
| Unsorted | SQLite | 3.30 s | 25 MB | 34.9 MB |
| Sorted | `bbolt` | 0.52 s | 38 MB | 104.7 MB |
| Sorted | SQLite | 0.87 s | 23 MB | 35.7 MB |

### Library behaviour

- **DoT:** a query over TLS between the library's own server and client succeeded.
- **DoH:** the `dnshttp` package works with `net/http`, and its tests pass. It sets
  `Cache-Control: max-age=600` on every response, whatever the TTL of the records.
- **DoQ:** the README lists it as not implemented.
- **Unsafe buffer reuse:** if a handler replaces a server message's `Data` with a smaller buffer, the
  pool can later hand out a slice that runs past its end. Reproduced.
- **Data race on shutdown:** stopping a TCP server while a request is in progress. Reproduced with
  `-race`.
- **TCP half-close:** if a client stops sending before its reply is ready, the reply is dropped.
- **Dots inside a label** are treated as separators, so such a name is forwarded as a different one.

## From reading the source, not tested

- The client appears to give up on the first reply with the wrong ID, instead of waiting for the right
  one.
- Handlers receive the client's address, which is what view selection needs. The prototype had no
  views.

## Not verified

- Real Raspberry Pi hardware, SD card speed or wear. Use the timings only to compare the backends.
- Memory over long periods, with a DNS cache, or while swapping blocklists.
- Statistics and query-log workloads, where SQLite would have an advantage.
- The library's performance claims.

## Sources

- [miekg/dns v2](https://codeberg.org/miekg/dns)
- [bbolt](https://github.com/etcd-io/bbolt)
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)
