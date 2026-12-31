# Blocklist sync: send the lists or the compiled file

- Date: 2026-12-31. The lists are versions of 24 to 31 December 2026.
- Related: [RFC 0005](../rfc/0005-clustering-design.md), [RFC 0006](../rfc/0006-clustering-data.md),
  [RFC 0011](../rfc/0011-blocklist-design.md),
  [compiled blocklist](2026-12-31-001-compiled-blocklist-performance.md),
  [cluster messages](2026-12-29-005-cluster-messages.md)

## Question

Every node of a cluster must block from the same lists. Should the primary send a standby

- **A, the lists:** normalised and compressed, which the standby compiles itself, as RFC 0006 proposes, or
- **B, the compiled file,** which the standby only checks and swaps in?

What does each cost in time, memory, bandwidth, CPU and disk writes, for a first sync and for a daily update?

## Conclusions

- **On cost to the standby alone, B wins. On bandwidth, A wins, by less than expected.** With seven lists and
  2.03 million names, A sends 16.3 MB and B 23.1 MB. A then takes about 0.95 s of CPU and 65 MB of disk writes, and
  B 0.02 s and 23 MB.
- **Memory does not decide it.** Both stream. The standby peaked at 18 to 25 MB with A and 16 to 21 MB with B.
- **Which is faster depends on the board.** On the test machine, A is faster below about 60 Mbit/s
  (calculated from the runs). On a Raspberry Pi 3, B is probably faster at every speed tested, because compiling may take half a minute (estimate).
- **Daily, whole lists are wasteful.** Six of the seven lists were different within a week, and five changed on
  every single day. Sending the changed ones takes 14.6 to 15.4 MB a day, nearly a full sync. The names that changed
  fit in 0.3 to 0.8 MB.
- **With changes only, A and B send the same amount:** 0.82 and 0.88 MB on the busiest day. B then needs 0.1 s of
  CPU, and A 1.4 s.
- **Sending only the changed buckets of B does not work well.** Hashing spreads changes evenly: 49 to 99% of the
  buckets changed each day. A new hash seed, which every compile takes today, changes all of them.
- **B cannot replace A, only be added to it.** A standby without the lists cannot compile after it becomes primary,
  show the line that blocked a name, or rebuild its file.

Recommendations (judgements, not decisions):

1. Keep A as the base. B's gain is seconds of background work, while the old file still answers queries. Its price is
   a second mechanism, one shared seed, and nodes that must agree on the file format.
2. If daily traffic matters, add changes by line to A before considering B. That cuts it about 20 to 40 times.
3. Fetch bulk data with `GET` and `Range`, not inside JSON messages, which add 34%.
4. If compiling proves too slow on a real Raspberry Pi 3, add B in its [slim form](#variants-of-b) as an
   optimisation, with the lists following afterwards.

## Method

- **Data:** the seven lists of the [earlier research](2026-12-31-001-compiled-blocklist-performance.md), one version
  for each of eight days, taken from Git history. HaGeZi's own repository on GitHub returned 404, so its three
  lists are the copies in AdGuard's registry, as `||name^` rules.
- **Normalised** means one name on each line, sorted, without duplicates, and `||name^` where subdomains are
  included. A shorter flag saves under 1% after gzip. "gzip" is Go's `compress/gzip` at level 6 unless noted.
- **Code:** the compiler, reader and cluster packages of the working tree, copied and driven by throwaway programs.
  They are not kept.
- **Transfer:** primary, link and standby in three containers. TLS 1.3 with certificates on both sides. The standby asks
  for 64 KiB at a time, computes a SHA-256 hash, and syncs each file to disk. The link was a proxy that limits speed and
  counts bytes. Transfers took 4 to 10% longer than its nominal speed implies, and up to 24% in a few runs.
- **Machine:** Go 1.27.5 on an Apple M4 Pro, Docker 29.10.2, `linux/arm64`, ext4. The primary and the standby each had
  1 CPU, 64 MiB, no swap and a Go memory limit of 51 MiB. **This is not a Raspberry Pi.**
- Transfers were run three times. Sizes are exact, and were computed once. A first batch with limited speed was
  dropped because the link was too slow. The computer slept once during the second, between or within runs at
  100 Mbit/s.
- MB means 10^6 bytes, and MiB 2^20.

## Measured

### Sizes

| | As it is | gzip 1 | gzip 6 | gzip 9 | zstd 19 | xz 6 |
| --- | --- | --- | --- | --- | --- | --- |
| **A,** seven lists | 53.8 MB | 17.4 | **16.2** | 15.6 | 13.6 | 13.1 |
| **B,** compiled file | **22.9 MB** | 22.0 | 21.3 | 19.9 | 19.9 | 18.5 |
| of which buckets | 18.5 MB | 17.6 | 16.8 | 15.8 | 15.7 | 14.5 |
| of which the filter | 4.2 MB | 4.2 | 4.2 | 3.9 | | |
| of which the index | 0.26 MB | 0.26 | 0.26 | 0.21 | | |

- zstd and xz were run as command-line tools. They are **not in the standard library**, and save 16 to 19% on A.
- Compressing B is hardly worth it: 7% less to send, and nearly twice the disk writes if it is stored first.
- A pays for overlap and B does not. OISD big is there in two formats, which costs A 1.7 MB.

By list, with gzip: TIF 5.9 MB, Gambling 3.3, Ultimate 2.2, OISD 1.7 in each format, 1Hosts 0.8, StevenBlack 0.6.

### How much changes in a day

Each day against the one before. All B columns use one fixed seed. "Buckets" is the size as it is.

| Day | Names added, removed (TIF) | A, changed lists whole | A, changed lines, gzip | B, buckets changed | B, those buckets | B, changed entries, gzip |
| --- | --- | --- | --- | --- | --- | --- |
| 25 | 9,474, 11,061 | 14.6 MB | 0.34 MB | 49% | 9.2 MB | 0.35 MB |
| 26 | 13,684, 24,123 | 14.6 MB | 0.40 MB | 53% | 10.0 MB | 0.39 MB |
| 27 | 25,695, 20,808 | 15.2 MB | 0.62 MB | 73% | 13.7 MB | 0.67 MB |
| 28 | 19,025, 15,480 | 14.7 MB | 0.38 MB | 53% | 10.1 MB | 0.39 MB |
| 29 | 13,053, 14,448 | 15.3 MB | 0.44 MB | 54% | 10.2 MB | 0.41 MB |
| 30 | 11,521, 50,317 | 14.6 MB | 0.53 MB | 94% | 17.4 MB | 0.58 MB |
| 31 | 62,284, 28,392 | 15.4 MB | 0.81 MB | 99% | 18.5 MB | 0.84 MB |
| 24 to 31 | | | 2.95 MB | 100% | 18.7 MB | 3.01 MB |

- TIF changed by 2 to 11% a day, Ultimate and Gambling by 0.9 to 5%, OISD by 0.5 to 0.9%. StevenBlack changed on
  three of seven days, once by 22%. 1Hosts did not change.
- On days 30 and 31, part of the change in buckets is only **set numbers** that moved. With stable numbers, 68% and
  81% of the buckets would have changed. Adding a list also moves every set number.
- `zstd --patch-from`, a general binary patch, needed 2.8 MB for B on day 31, and 0.79 MB for A.

**One list changed,** from day 30 to 31, and the others not:

| List | A, whole | A, changed lines | B, buckets changed | B, those buckets | B, changed entries |
| --- | --- | --- | --- | --- | --- |
| TIF | 5.9 MB | 0.66 MB | 97% | 18.3 MB | 0.68 MB |
| Gambling | 3.3 MB | 0.063 MB | 16% | 3.0 MB | 0.092 MB |
| Ultimate | 2.2 MB | 0.035 MB | 6% | 1.1 MB | 0.034 MB |
| OISD, one format | 1.7 MB | 0.014 MB | 2% | 0.35 MB | 0.011 MB |

**A model, not real data:** in every list, a random share of the names is touched, half of them removed and half
replaced by new ones.

| Touched | A, changed lines | B, buckets changed | B, those buckets | B, changed entries |
| --- | --- | --- | --- | --- |
| 0.1% | 0.021 MB | 4% | 0.71 MB | 0.021 MB |
| 1% | 0.23 MB | 32% | 6.2 MB | 0.21 MB |
| 5% | 1.18 MB | 86% | 16.2 MB | 0.98 MB |

This follows 1 − e^(−changes ÷ 65,536), so sending whole buckets is only
worthwhile for very small changes. At 1% it already sends 30 times more than the changed entries.

### Variants of B

- **Slim:** the filter, index and checksums can be made again from the entries. Sorted hashes can be sent as differences.
  Together with gzip this gives **14.4 MB, less than A.** The standby rebuilt the file byte for byte.
- **Changed entries:** the same encoding, holding only entries that differ, and a table of old to new set numbers. The
  result was again identical. It needs the same seed for both files, and the standby's current file must be the one the
  primary compares with.

### Transfer and receiver, by link speed

Seconds from the first request until the new file is open, as the range of three runs. The daily rows are 30 to 31
December, the busiest day.

| | Sent on the wire | No limit | 100 Mbit/s | 20 Mbit/s | 1 MiB/s |
| --- | --- | --- | --- | --- | --- |
| **First sync** | | | | | |
| A, lists | 16.3 MB | 1.0–3.2 | 2.3–4.1 | 7.8–9.7 | 17–18 |
| B, as it is | 23.1 MB | 0.1 | 2.0–2.1 | 9.7–9.8 | 23–24 |
| B, gzip | 21.4 MB | 0.2 | 3.2–3.3 | 9.2–9.3 | 21–23 |
| B, slim | 14.5 MB | 0.3 | 1.4–2.0 | 6.3–6.4 | 15 |
| **Only TIF changed** | | | | | |
| A, the whole list | 5.9 MB | 0.9–1.0 | 1.4–1.7 | 3.4–5.5 | 7.2 |
| **Daily, all lists** | | | | | |
| A, changed lines | 0.82 MB | 1.4 | 1.4–3.6 | 1.7–2.4 | 2.3–4.0 |
| B, changed entries | 0.88 MB | 0.1 | 0.2–0.3 | 0.5 | 1.1 |

- B as it is costs the same every day as the first time. A with whole lists costs 14.6 to 15.4 MB, so nearly the same as
  its first sync.
- The upper ends for A are runs that waited 1.5 to 2 s more for the disk, with the same CPU.
- Bytes are counted inside TCP. IP and Ethernet add about 4% to every row.

**Cost on the standby,** after the transfer:

| | CPU | Peak memory while fetching | Peak memory after it | Written to disk |
| --- | --- | --- | --- | --- |
| A, lists | 0.87–1.34 s | 11–14 MB | 18–25 MB | 65 MB |
| A, only TIF | 0.89–1.14 s | 12–14 MB | 20–25 MB | 54 MB |
| A, changed lines, gzip 1 | 1.3–1.6 s | 10–14 MB | 19–26 MB | 66 MB |
| B, as it is | 0.02–0.03 s | 12–14 MB | 16–21 MB | 23 MB |
| B, gzip | 0.13–0.24 s | 11–14 MB | 16–19 MB | 44 MB |
| B, slim | 0.20–0.50 s | 12–14 MB | 21–25 MB | 37 MB |
| B, changed entries | 0.08–0.18 s | 10–14 MB | 19–27 MB | 24 MB |

- Memory is the peak of the whole test process, which used 9 to 14 MB before it began. It had no DNS server.
- Fetching over TLS took another 0.02 to 0.5 s of CPU, more when the link was slow.
- **The primary** peaked at 12 to 21 MB, whatever it sent.
- **A's 65 MB** are the lists (16), the compiled file (23) and the compiler's temporary file (26). That file reached the
  disk at 64 MiB of memory, but not at 128 MiB or more, where A wrote 39 MB. So the earlier finding that it is
  deleted in time depends on free memory. An 8 MiB buffer peaked at 30 to 32 MB and took 0.8 s of CPU.
- Applying changed lines means reading and compressing the whole list again. Most of the time is still the compile.
- **At 24 MiB** both worked in three of three runs. A then read 125 to 130 MB back from disk, and B 26 to 31 MB.
- Work on the primary, on macOS: 0.6 s to normalise and compress the lists, which RFC 0011 needs anyway, 0.03 s for the
  changed entries and 0.19 s for the slim form. The last two held both files in memory.

### What the transport adds

| | A | B |
| --- | --- | --- |
| Payload | 16.20 MB | 22.94 MB |
| `GET` with `Range`, 64 KiB | 16.28 MB (+0.5%) | 23.07 MB (+0.6%) |
| Today's JSON message, base64, 64 KiB | 21.68 MB (+34%) | 30.70 MB (+34%) |

- The cluster code can only carry binary data as base64 inside the envelope today. `GET` with `Range` had to be added.
- **Asking for one chunk at a time is slow over a distance.** At 100 Mbit/s with 10 ms of delay, B took 6.4 s in chunks of
  64 KiB and 2.2 s in chunks of 1 MiB. With 2 ms it took 2.9 s, and without delay 2.0 s.

## Estimated for a Raspberry Pi

**Nothing here was measured on one.** Public Geekbench results put one core of a Pi 4 at about 250 and an M4 Pro at about
3,350, so 13 times slower. A Pi 3 B+ is about 2.4 times slower than a Pi 4, so about 30 times in all. SD cards write about
20 MB/s in these boards. The CPU times above are multiplied, disk time is added, and the measured transfer time is kept.
The CPU factor could be wrong by a factor of two either way.

| Pi 3 B+, seconds | 100 Mbit/s | 20 Mbit/s | 1 MiB/s | Of which CPU |
| --- | --- | --- | --- | --- |
| A, first sync, or daily with whole lists | 33 | 39 | 49 | 29 |
| B, first sync, or daily | 4 | 12 | 25 | 1 |
| B, slim, first sync | 9 | 14 | 23 | 6 |
| A, changed lines | 44 | 44 | 45 | 41 |
| B, changed entries | 4 | 5 | 5 | 3 |

On a Pi 4, compiling would take about 12 s instead of 29. TLS and SHA-256 are left out. These boards have no
instructions for AES, so they add a few seconds, and more for B.

**Is that a problem?** Probably not. It is one core, once a day, in the background. Wear is small as well: 65 MB a day is
24 GB a year, against 8 GB for B. A person waits only when a node joins.

## Inferred

**What else separates them:**

| | A, lists | B, compiled file |
| --- | --- | --- |
| Standby becomes primary | Has all lists | Must download every list before it can compile a change |
| Show the line that blocked a name | On any node | Only where the lists are |
| File damaged, or new format after an upgrade | Compiles again | Fetches again |
| Nodes of different versions | Only the line format must agree | The file format must agree, so upgrades need care |
| Hash seed | One for each node | One for all, so learning it from one node helps against every node |
| A list is turned off | Nothing to send | A new file, or its changed entries |
| Data from another node | Names, parsed and checked | A binary file: bounds and checksums are checked, but not that it matches the lists |

- **B and the lists together** cost 31 MB (slim) to 39 MB for the first sync, and 1.7 MB on the busiest day with
  changes only.
- **That a list host can vanish is real:** HaGeZi's GitHub repository was gone on the day of this test. Nodes that keep
  the lists are not affected.
- If A sends changed lines, the content hash must cover the **uncompressed** list, sorted. Two versions of Go may
  compress the same text differently. RFC 0011 does not sort lists yet. The published ones compress as well unsorted.
- A node that missed several updates needs either changes between any two versions or the whole list. Whole lists are the
  simple fallback.
- B with a fixed seed would weaken the reason for a new key in each file, given in RFC 0011.

## Not verified

- A Raspberry Pi, an SD card, 32-bit ARM or real Wi-Fi.
- **Imitating a slow board failed.** A limit of 7% of one CPU tripled the CPU time counted for the same work, so those runs
  were dropped.
- The whole app syncing while it answers queries, or several standbys at once.
- Interrupted transfers, resuming, and hostile data in the slim form or in changes.
- Making changes on the primary as a stream. The test programs held both versions in memory.
- Other choices of lists. Small, stable lists would change less than these.
- The Geekbench pages refused automated access, so those scores come from search results.

## Sources

- Lists: AdGuard [HostlistsRegistry][registry] (`filter_44`, `filter_47` and `filter_49`: HaGeZi TIF, Gambling and
  Ultimate), [OISD][oisd] (`domainswild2_big.txt` and `abp_big.txt`), [1Hosts Lite][1hosts] and [StevenBlack][stevenblack].
- Raspberry Pi 4: [Geekbench 6][pi4]. Raspberry Pi 3 B+: [Geekbench 5, by J. Geerling][pi3], against
  [Pi 4 results][pi4-gb5]. M4 Pro: [Geekbench 6][m4].
- SD cards: [bret.dk][sd], 20.1 MB/s on a Pi 3 B+ and 30.3 MB/s on a Pi 4 in blocks of 1 MB.
- Encryption without AES instructions: [eduVPN][crypto], 26 MB/s for AES-256-GCM and 160 MB/s for ChaCha20-Poly1305 on a
  Pi 3 B+.

[registry]: https://github.com/AdguardTeam/HostlistsRegistry/tree/main/assets
[oisd]: https://github.com/sjhgvr/oisd
[1hosts]: https://github.com/badmojr/1Hosts/blob/master/Lite/domains.wildcards
[stevenblack]: https://github.com/StevenBlack/hosts/blob/master/hosts
[pi4]: https://browser.geekbench.com/v6/cpu/10032961
[pi4-gb5]: https://browser.geekbench.com/v5/cpu/21819994
[pi3]: https://github.com/geerlingguy/sbc-reviews/issues/16
[m4]: https://browser.geekbench.com/macs/macbook-pro-14-inch-2024-14c-cpu-20c-gpu
[sd]: https://bret.dk/raspberry-pi-microsd-card-performance-across-the-pi-family/
[crypto]: https://argon.tuxed.net/fkooman/eduvpn.org/blog/openvpn_modern_crypto_part_iii.html
