# Compiled blocklist: memory, CPU, disk and lookups

- Date: 2026-12-31. The lists were downloaded on the same day.
- Related: [RFC 0002](../rfc/0002-product-requirements.md), [RFC 0011](../rfc/0011-blocklist-design.md),
  [blocked names in SQLite](2026-12-30-001-blocked-names-in-sqlite.md),
  [blocklist structures](2026-12-26-002-blocklist-structures.md)

## Question

How much memory, CPU and disk does the blocklist compiler in `app/internal/blocklist` need, in the
whole app and in a container, for 500,000 to 4 million names? What is the smallest container that works
while queries are answered? How fast are lookups?

## Conclusions

- **64 MB is enough for what exists today,** with a compile buffer of 1 MiB, buckets read from the file
  and a Go memory limit. The smallest container that worked was 26 MiB at 2 million names and 40 MiB at
  4 million. The parts not built yet (SQLite, DNS cache, statistics) will need more.
- **The default compile buffer of 32 MiB is too large.** At 2 million names it takes 98 MB at the peak
  instead of 31 MB, to save 0.2 s of CPU. It is also over the 16 MB that RFC 0002 allows.
- **Go does not read the memory limit of a container.** The app must set one. Without it, the smallest
  container was up to 12 MiB larger.
- **A larger buffer rarely saves disk writes.** The temporary file is deleted before Linux writes it to
  disk, unless memory is very short.
- **Lookups take about 0.1 µs in memory and 0.4 µs from the cached file,** against 7 µs in SQLite.
- The Bloom filter makes lookups faster in memory too, so it is worth loading in both modes.

Recommendations (judgements, not decisions): a default buffer of 1 MiB, a memory limit set at startup,
and `file` mode on small boards.

## Method

- Go 1.27.5 on an Apple M4 Pro. **This is not a Raspberry Pi:** its core and disk are far faster.
- **"File" and "memory" mode** are those of RFC 0011: buckets read on demand, or all loaded.
- **Lookups were measured with a throwaway version,** because the reader had no lookup at the time. It checks the
  filter, reads one bucket, verifies its checksum in `file` mode and searches it, for the name and each
  parent. It treats every list as applying to every client.
- **Containers:** Docker 29.10.2, `linux/arm64`, kernel 7.0, cgroup v2, 1 CPU, no swap, data on an ext4
  volume. The app was the real `serve` with its DNS and HTTP servers, and with the blocklist connected in
  place of the upstream. There was no rate limit for clients.
- A second container served the lists, uncompressed, and sent the queries: 1,000 each second over UDP,
  a fifth of them for blocked names, all from one address.
- Memory was sampled every 10 ms. CPU and disk are from the cgroup's `cpu.stat` and `io.stat`.
- **Names:** 2,537,115 real ones, from the lists below. The rest are real names with `cdn2.` in front:
  about 15% at 3 million and 37% at 4 million. Each set was split into sorted lists of 500,000.
- MB means 10^6 bytes, and MiB 2^20. The code is not kept in the repository.

## Measured

### Compiling real lists

Seven lists as published, with 2,558,602 lines and 2,029,976 different names, on macOS without a
container. Memory is the peak of the whole test process. Each figure is one run.

| Buffer | Time | Memory | Temporary file | Compiled file |
| --- | --- | --- | --- | --- |
| 1 MiB | 0.72 s | 19 MB | 25.6 MB | 22.7 MB |
| 8 MiB | 0.63 s | 29 MB | 25.6 MB | 22.7 MB |
| 32 MiB | 0.60 s | 54 MB | 25.6 MB | 22.7 MB |
| 64 MiB | 0.57 s | 62 MB | none | 22.7 MB |

- The names were on only 58 different combinations of lists. OISD big is there in two formats, which
  adds about 220,000 entries.
- The order of the lists does not help: the file is ordered by hash.

### Lookups

Microseconds on macOS, 50,000 names for each figure, with the file cached. Names have `www.` in front.
The clock has steps of about 0.04 µs. The lists are those of the SQLite research, in newer versions.

| | 1.29M p50 | p95 | p99 | 2.03M p50 | p95 | p99 |
| --- | --- | --- | --- | --- | --- | --- |
| In memory, listed through a parent | 0.08 | 0.17 | 0.21 | 0.13 | 0.25 | 0.33 |
| In memory, not listed | 0.08 | 0.13 | 0.17 | 0.08 | 0.13 | 0.17 |
| In memory without the filter, listed | 0.13 | 0.25 | 0.29 | 0.13 | 0.21 | 0.25 |
| In memory without the filter, not listed | 0.13 | 0.21 | 0.25 | 0.17 | 0.21 | 0.29 |
| From the file, listed through a parent | 0.38 | 0.54 | 0.58 | 0.42 | 0.58 | 0.67 |
| From the file, not listed | 0.08 | 0.13 | 0.17 | 0.08 | 0.13 | 0.17 |

Means at 2.03M: 0.10 and 0.07 µs in memory with the filter, for listed and not listed names, and 0.13
and 0.16 µs without it.

**The lookup now in the code** was measured afterwards with `BenchmarkLookup`: 1 million made-up names of
similar form, and `www.` in front. Means of three runs were 0.12 µs for listed names in memory, 0.44 µs
from the cached file, and 0.09 to 0.10 µs for names not listed in either mode. It allocates nothing. It
verifies the checksum of a bucket in memory too. The container figures below use the throwaway version.

### Memory of an open database

On the Go heap. Lookups allocate nothing.

| | 1.29M names | 2.03M names |
| --- | --- | --- |
| `file` mode | 2.4 MB | 4.5 MB |
| `memory` mode | 12.9 MB | 21.0 MB |
| of which the filter | 2.1 MB | 4.2 MB |
| of which the buckets, `memory` mode only | 10.6 MB | 16.5 MB |

The filter is rounded up to a power of two. At 10 bits for each name, 2 million need only 2.5 MB.

### The whole app in a container

A limit of 768 MiB, so memory was never short, and no Go memory limit. "First" is the first download and
compile. "Refresh" is a second one while the first database answers 1,000 queries each second. "With
cache" includes the file cache, which Linux can take back. One run for each row.

| Names | Mode | Buffer | App memory, first | App memory, refresh | With cache | CPU, refresh (s) | Written, refresh (MB) | Temporary file (MB) | Query p99 (ms) | Slowest (ms) |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 500K | file | 1 MiB | 18 | 19 | 41 | 0.15 | 14.6 | 5 | 0.16 | 0.2 |
| 500K | file | 32 MiB | 28 | 41 | 56 | 0.14 | 14.6 | 0 | 0.15 | 0.2 |
| 500K | file | 128 MiB | 26 | 42 | 55 | 0.14 | 14.6 | 0 | 0.17 | 0.2 |
| 500K | memory | 32 MiB | 26 | 48 | 61 | 0.14 | 14.6 | 0 | 0.18 | 0.2 |
| 1M | file | 1 MiB | 18 | 24 | 71 | 0.31 | 28.8 | 10 | 0.14 | 0.2 |
| 1M | file | 32 MiB | 34 | 58 | 93 | 0.25 | 28.8 | 0 | 0.10 | 0.1 |
| 1M | file | 128 MiB | 37 | 63 | 98 | 0.26 | 28.8 | 0 | 0.15 | 1.3 |
| 1M | memory | 32 MiB | 34 | 67 | 101 | 0.27 | 28.8 | 0 | 0.15 | 0.2 |
| 2M | file | 1 MiB | 22 | 31 | 124 | 0.71 | 57.0 | 20 | 0.12 | 2.8 |
| 2M | file | 32 MiB | 55 | 98 | 168 | 0.51 | 57.0 | 0 | 0.12 | 0.2 |
| 2M | file | 128 MiB | 58 | 103 | 177 | 0.51 | 57.0 | 0 | 0.14 | 0.2 |
| 2M | memory | 32 MiB | 55 | 113 | 187 | 0.52 | 57.0 | 0 | 0.15 | 0.7 |
| 3M | file | 1 MiB | 22 | 31 | 177 | 1.07 | 85.5 | 30 | 0.23 | 3.9 |
| 3M | file | 32 MiB | 58 | 100 | 244 | 0.82 | 85.5 | 30 | 0.18 | 3.6 |
| 3M | file | 128 MiB | 75 | 134 | 246 | 0.75 | 85.5 | 0 | 0.13 | 0.2 |
| 3M | memory | 32 MiB | 58 | 92 | 235 | 0.83 | 85.5 | 30 | 0.20 | 0.3 |
| 4M | file | 1 MiB | 27 | 44 | 248 | 1.44 | 120.8 | 40 | 0.24 | 5.5 |
| 4M | file | 32 MiB | 66 | 113 | 315 | 1.11 | 120.8 | 40 | 0.22 | 5.4 |
| 4M | file | 128 MiB | 100 | 180 | 342 | 1.06 | 120.8 | 0 | 0.16 | 2.2 |
| 4M | memory | 32 MiB | 64 | 122 | 309 | 1.11 | 120.8 | 40 | 0.11 | 2.6 |

- **No query was lost or answered wrongly,** here or in the smallest containers.
- Nothing was read from disk: the files stayed in the cache.
- The bytes written are the lists as downloaded and the compiled file, whatever the buffer. The
  temporary file did not reach the disk.
- Before any list, the app took 13 to 15 MB.
- Answering 1,000 queries each second took 7 to 9% of the CPU. As fast as possible, it answered
  169,000 to 184,000 each second.

### The smallest container

The same steps with less and less memory. Each size below passed three runs in a row without a crash and
with under 1% of queries lost. At the next smaller size, the app was killed for lack of memory. The Go
memory limit was 80% of the container, except where there was none.

| Names | `file`, 1 MiB | `file`, 1 MiB, no Go limit | `memory`, 1 MiB | `file`, 32 MiB |
| --- | --- | --- | --- | --- |
| 500K | 16 MiB | 18 MiB | 18 MiB | 30 MiB |
| 1M | 14 MiB | 18 MiB | 28 MiB | 44 MiB |
| 2M | 26 MiB | 30 MiB | 48 MiB | 56 MiB |
| 3M | 26 MiB | 32 MiB | 64 MiB | 56 MiB |
| 4M | 40 MiB | 52 MiB | 88 MiB | 64 MiB |

- Expect a few MiB of noise: 1 million names needed less than 500,000. Eight searches ran at once.
- At these sizes a refresh also read 14 to 455 MB from disk where the buffer was 1 MiB, because the
  files no longer stayed in the cache. The temporary file did reach the disk, adding 5 to 40 MB.
- With the 32 MiB buffer, the p99 of queries during a refresh rose to between 14 and 34 ms.

### Go and container limits

In the source of Go 1.27.5, the runtime takes `GOMAXPROCS` from the CPU limit of the cgroup
([documentation][gomaxprocs]). For memory it reads only the `GOMEMLIMIT` variable, and has no limit if that
is not set ([documentation][gomemlimit]). The app can read `/sys/fs/cgroup/memory.max` at startup and call
`debug.SetMemoryLimit`. With cgroup v1 the limit is in `memory/memory.limit_in_bytes` instead.

## Inferred

- **Container sizes to plan for** once SQLite, the DNS cache and statistics exist, for which RFC 0002
  allows 104 MB: 64 MB for about 1 million names with a small cache, 128 MB for 2 million with a moderate
  one, and 256 MB for 2 million with everything at full size.
- With the 32 MiB buffer, memory is high in a refresh probably because the buffer of the previous compile
  has not been collected yet. A memory limit makes Go collect it sooner.
- Plain names in lists such as HaGeZi `onlydomains` and OISD `domainswild2` are meant to include their
  subdomains. The compiler follows RFC 0011 and matches them exactly, so it would block less than those
  lists intend.

## Not verified

- A Raspberry Pi, an SD card or 32-bit ARM. Reads that miss the cache will be much slower there.
- Lists downloaded over the internet, over TLS or compressed.
- Rules that depend on the client, or an allowlist beside the blocklist.
- A slow disk on which compiling takes long enough for Linux to write out the temporary file.

## Sources

- Lists: HaGeZi [Threat Intelligence Feeds][tif], [Ultimate][ultimate] and [Gambling][gambling], OISD big
  as [names][oisd] and as [rules][oisd-abp], [1Hosts Lite][1hosts] and [StevenBlack][stevenblack]. The
  containers also used [OISD nsfw][nsfw], which gave the names not listed in the lookups.
- [Go: GOMAXPROCS][gomaxprocs]
- [Go: SetMemoryLimit][gomemlimit]

[tif]: https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/tif-onlydomains.txt
[ultimate]: https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/ultimate-onlydomains.txt
[gambling]: https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/gambling-onlydomains.txt
[oisd]: https://big.oisd.nl/domainswild2
[oisd-abp]: https://big.oisd.nl/
[nsfw]: https://nsfw.oisd.nl/domainswild2
[1hosts]: https://raw.githubusercontent.com/badmojr/1Hosts/master/Lite/domains.wildcards
[stevenblack]: https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts
[gomaxprocs]: https://pkg.go.dev/runtime#GOMAXPROCS
[gomemlimit]: https://pkg.go.dev/runtime/debug#SetMemoryLimit
