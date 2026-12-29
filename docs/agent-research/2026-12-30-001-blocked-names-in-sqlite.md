# Blocked names in SQLite, with real lists of 1.3 and 2.0 million names

- Date: 2026-12-30. The lists were downloaded on 2026-12-29.
- Related: [RFC 0002](../rfc/0002-product-requirements.md), [RFC 0011](../rfc/0011-blocklist-design.md),
  [schema draft](../../app/sql-schema.sql),
  [blocklist structures](2026-12-26-002-blocklist-structures.md),
  [DNS library and storage](2026-12-26-001-dns-library-and-storage.md)

## Question

If blocked names are kept in SQLite, how large is the database at over 1 million and at 2 million
names, how fast are lookups, how long does it take to create it and to update it, and what is the
fastest way to fill it? How large are the lists as files, plain and compressed?

## Conclusions

| At | 1,276,212 names | 2,015,582 names |
| --- | --- | --- |
| Lists as downloaded | 30.3 MB | 43.6 MB |
| The same, each compressed with gzip | 10.8 MB | 13.9 MB |
| SQLite database | 45.2 MB | 66.5 MB |
| File from RFC 0011 | 12.9 MB | 19.8 MB |
| SQLite lookup, name and all parents, median | 6 to 7 µs | 6 to 7 µs |
| RFC 0011 lookup, in memory, median | 0.2 µs | 0.2 µs |
| Create the SQLite database, fastest way | 1.4 s | 2.0 s |
| Create the RFC 0011 file | 0.3 s | 0.4 s |

- **Fastest way to fill SQLite:** sort the names first, then insert 100 rows with each statement into a
  new file without a journal, sync it and rename it into place. It was 8 to 10 times faster than
  inserting in random order in transactions of 10,000.
- **Sorting matters more than anything else.** In random order, 2 million names wrote 11.4 GB to disk
  to make a 66 MB file. Sorted, it was 142 MB with a write-ahead log and 66 MB without.
- **Updating:** for one list that changed by 1%, writing only the difference took 0.45 s and wrote
  about 33 MB. The way in the schema draft, a new copy beside the old one, took 2.5 to 2.8 s, wrote
  260 to 330 MB and left the file about half as large again at 1 million names.
- SQLite is fast enough for a home network on this hardware. RFC 0011 is still better in every
  measure here, and keeps the database off the query path.

Recommendation (a judgement, not a decision): keep the RFC 0011 file for queries. If the names must
also be in SQLite, for example to browse them, rebuild the whole file after each refresh, and do not
update it in place.

## Method

- Go 1.27.5, `modernc.org/sqlite` v1.64.0 through `database/sql`, `CGO_ENABLED=0`, 4 KB pages and the
  default 2 MB page cache.
- Tables: `list_copy` and `blocked_name` from the schema draft, with their checks. One row for each
  name and list.
- **Linux:** `linux/arm64`, `alpine:3` in Docker, 1 CPU, 256 MB of memory without swap, no network, on
  a normal volume. **macOS:** an Apple M4 Pro. Figures are from Linux unless stated.
- **Neither is a Raspberry Pi with an SD card.** The container limits CPU time and memory, but its
  core and its disk are far faster.
- Each figure is the median of 3 runs or more, each in a process of its own. Other programs were using
  the machine, and part of the two series ran at the same time. Medians on the two systems were
  mostly within 20% of each other, apart from single synced inserts, cold lookups and four readers.
- MB means 10^6 bytes. The code is not kept in the repository.

### Lists

All names are real. No generated names were needed to create the databases.

| List | Lines | Unique names | New to the set | Downloaded | gzip -6 | zstd -3 |
| --- | --- | --- | --- | --- | --- | --- |
| [HaGeZi Threat Intelligence Feeds][tif] | 852,329 | 852,316 | 852,316 | 15.15 MB | 5.57 MB | 5.79 MB |
| [HaGeZi Ultimate][ultimate] | 308,371 | 308,358 | 266,789 | 6.21 MB | 2.13 MB | 2.19 MB |
| [OISD big][oisd] | 220,131 | 220,117 | 58,276 | 4.29 MB | 1.65 MB | 1.68 MB |
| [1Hosts Lite][1hosts] | 102,275 | 102,259 | 44,409 | 2.04 MB | 0.78 MB | 0.78 MB |
| [StevenBlack][stevenblack] | 92,361 | 85,523 | 54,422 | 2.58 MB | 0.63 MB | 0.60 MB |
| **"1M" set, the five above** | | **1,276,212** | | **30.3 MB** | **10.8 MB** | **11.0 MB** |
| [HaGeZi Gambling][gambling] | 754,240 | 754,228 | 739,370 | 13.31 MB | 3.15 MB | 3.47 MB |
| **"2M" set, all six** | | **2,015,582** | | **43.6 MB** | **13.9 MB** | **14.5 MB** |

- The sets have 1,568,573 and 2,322,801 rows, because 19% and 13% of them repeat a name that is also
  on another list.
- Normalised as in RFC 0011, one name and a flag on each line, the files are about the same size: 31.0
  and 45.1 MB, or 10.9 and 14.0 MB with gzip.
- `gzip -9` saves almost nothing over `-6`. `zstd -19` saves about 12 to 15%.
- On macOS, compressing all six files with gzip took 0.85 s, and decompressing them 0.05 s.
- The finished database compresses to 16.5 and 22.7 MB with gzip. The RFC 0011 file hardly compresses,
  to 11.8 and 18.2 MB, because it holds hashes.

Names used for "not listed" lookups are real too: 50,000 from another list ([OISD nsfw][nsfw]) that
are not in the set.

## Measured

### Size

| | 1M | 2M |
| --- | --- | --- |
| Database, as created from sorted names | 45.2 MB | 66.5 MB |
| For each unique name | 35 bytes | 33 bytes |
| After `VACUUM` | 39.8 MB | 58.5 MB |
| Without `WITHOUT ROWID` | 95.2 MB | 140.3 MB |
| Without the checks | 45.2 MB | 66.5 MB |
| One row for each name, with a number for its set of lists | 35.3 MB | 55.3 MB |
| A 64-bit hash in place of the name | 19.8 MB | 31.8 MB |
| RFC 0011 file, filter included | 12.9 MB | 19.8 MB |
| RFC 0011 memory, `memory` mode / `file` mode | 11.0 / 2.2 MB | 16.9 / 3.2 MB |

The checks cost no space but about 0.4 to 0.55 s when creating the file (macOS). There were only 31
distinct sets of lists at 1M.

### Lookups

Microseconds through prepared statements, 50,000 names for each figure. "Parents" means the name with
`www.` in front and all its parent domains, asked for with one `IN (...)`.

| | 1M p50 | p95 | p99 | 2M p50 | p95 | p99 |
| --- | --- | --- | --- | --- | --- | --- |
| Exact, listed | 3.9 | 5.0 | 7.6 | 3.9 | 4.9 | 5.6 |
| Exact, not listed | 3.3 | 4.0 | 5.9 | 3.3 | 4.2 | 5.5 |
| Parents, listed through a parent | 7.1 | 10.1 | 13.0 | 6.9 | 9.7 | 11.9 |
| Parents, not listed | 6.0 | 7.6 | 10.0 | 6.1 | 7.7 | 9.2 |
| One statement for each parent, listed | 6.8 | 10.0 | 14.8 | 6.7 | 9.5 | 13.4 |
| One statement for each parent, not listed | 9.0 | 12.8 | 17.1 | 8.9 | 12.3 | 15.1 |
| Cold, listed through a parent | 39 | 102 | 165 | 43 | 107 | 178 |
| RFC 0011 in memory, parents, listed | 0.17 | 0.3 | 0.5 | 0.17 | 0.2 | 0.3 |
| RFC 0011 from the file, parents, listed | 0.50 | 0.8 | 1.5 | 0.50 | 0.8 | 1.3 |
| RFC 0011 from the file, cold | 20 | 40 | 68 | 29 | 46 | 64 |

- "Cold" is the first 2,000 lookups after dropping the file from the system's cache, with a 256 KB page
  cache. The disk behind it is an SSD.
- Queries per second for parents, half of them listed:

| | 1M, 1 reader | 1M, 4 readers | 2M, 1 reader | 2M, 4 readers |
| --- | --- | --- | --- | --- |
| Linux, 1 CPU | 141,000 | 98,000 | 139,000 | 81,000 |
| macOS, 14 cores | 137,000 | 165,000 | 125,000 | 168,000 |

- Four readers on macOS gave only 1.2 to 1.3 times the queries of one, and the median rose from about
  7 to 18 µs. The reason was not looked for.
- **The driver is most of the cost.** 50,000 lookups inside one statement took 1.2 µs each in
  `modernc.org/sqlite` and 1.3 µs in the C library through Python (1M, listed). The other 3 µs or so
  are the call through `database/sql`.

### Creating the database

Seconds from the downloaded files to a finished database, with peak memory of the process and bytes
written to disk.

| Way | 1M | 2M | Memory | Written, 1M / 2M |
| --- | --- | --- | --- | --- |
| Each row on its own, synced (extrapolated) | about 8 min | about 10 min | | |
| Each row on its own, not synced (extrapolated) | 16 s or more | 23 s or more | | |
| Transactions of 10,000, random order | 11.9 | 20.4 | 105 / 144 MB | 5.5 / 11.4 GB |
| Transactions of 10,000, order of the files | 3.8 | 4.8 | 105 / 144 MB | 792 / 940 MB |
| Transactions of 10,000, sorted | 2.4 | 3.4 | 105 / 148 MB | 96 / 142 MB |
| Sorted, 100 rows in each statement | 1.7 | 2.4 | 108 / 144 MB | 96 / 142 MB |
| New file, sorted, one row in each statement | 2.1 | 3.9 (3.0 to 5.1) | 107 / 146 MB | 45 / 66 MB |
| **New file, sorted, 100 rows in each statement** | **1.4** | **2.0** | 104 / 142 MB | 45 / 66 MB |
| Staging table, then `INSERT ... SELECT ... ORDER BY`, live file | 5.1 (3.2 to 5.3) | 8.7 (6.6 to 9.2) | 65 / 64 MB | 178 / 263 MB |
| The same into a new file | 2.3 | 5.2 (3.5 to 5.7) | 66 / 65 MB | 128 / 194 MB |
| RFC 0011 file | 0.3 | 0.4 | 49 / 49 MB | 29 / 44 MB |

- The extrapolations come from 5,000 rows into an empty table, at about 10 µs for each row, or 318
  and 256 µs with a sync. Real times would be longer, as inserts slow down when the table grows.
- The fastest way at 2M: parse 0.16 s, sort 0.32 s, insert 1.45 s, sync and rename 0.03 s.
- 10 rows in each statement were 10% slower than 100, and 1,000 were no faster. Passing 10,000 rows as
  one JSON text was slower than one row at a time.
- Random order with a 64 MB page cache was a little faster at 1M (9.2 s). At 2M it reached the 256 MB
  limit and took 146 s. On macOS, without the limit, it took 14 s.
- The write-ahead log grew to 4.4 MB when sorted, up to 34 MB in random order, and to the size of the
  whole database with one large `INSERT ... SELECT`.
- The staging table is the only way here that does not hold every name in memory.

### Updating

"1%" changes the largest list, 852,000 names: 0.5% go and as many new ones come. "All" replaces every
name of a list of 308,000. The database stays in use by a reader.

| Way | Change | 1M | 2M | Written, 1M / 2M | File after, 1M / 2M |
| --- | --- | --- | --- | --- | --- |
| New copy, then delete the old (schema draft) | 1% | 2.5 s | 2.8 s | 261 / 334 MB | 67.5 / 88.3 MB |
| | All | 1.0 s | 1.2 s | 107 / 136 MB | 55.7 / 76.7 MB |
| Only the difference | 1% | 0.43 s | 0.45 s | 32 / 34 MB | 45.3 / 66.5 MB |
| | All | 1.0 s | 1.1 s | 156 / 131 MB | 52.6 / 73.9 MB |
| Rebuild the whole file | 1% | 2.3 s | 3.3 s | 45 / 67 MB | 45.3 / 66.5 MB |
| | All | 2.3 s | 3.3 s | 46 / 68 MB | 46.3 / 67.5 MB |

- The rebuild used one row in each statement. With 100, it should take about as long as creating the
  file: 1.4 and 2.0 s.
- **Readers** were never refused. The median lookup rose from 6 or 7 µs to between 10 and 13 µs
  during an update, and to 22 to 27 µs while rebuilding at 2M. The longest single lookup in any run was
  20 ms on Linux with its single CPU, and 10 ms on macOS.
- **Ten updates in a row, 1% each:**

| Way | File, 1M | Written, 1M | File, 2M | Written, 2M |
| --- | --- | --- | --- | --- |
| New copy | 45.2 to 70.8 MB | 2,650 MB | 66.5 to 91.7 MB | 3,417 MB |
| Difference | 45.2 to 46.6 MB | 337 MB | 66.5 to 67.8 MB | 405 MB |
| Rebuild | 45.2 to 45.7 MB | 455 MB | 66.5 to 67.0 MB | 668 MB |

Freed pages are reused: with a new copy, the file grows by nearly all of it in the first update and
then by about 0.3 MB each time.

### Crashes

The process was killed during updates, and the live file was then checked:

- **Rebuild,** killed three times while writing the new file: the live file was intact and complete.
- **New copy,** killed twice while loading: the old copy was still active, and the half-loaded copy was
  marked `loading`.
- The half-written new file **passed `PRAGMA integrity_check`** all three times. The check must
  therefore never decide whether a file is complete. Only the rename may.

Not tested, but documented by SQLite:

- Without a journal, a crash in the middle of a transaction [very likely corrupts the file][pragma].
  That is acceptable only for a new file that is deleted and started again.
- With `synchronous=OFF`, a power loss can corrupt the file, so it must be synced before the rename. A
  power loss after that leaves the old or the new file, and both are complete.
- [Replacing a file that is in use][corrupt] is safe only if nobody writes to it. Readers keep the old
  file until they open the new one, and its space is freed when the last one closes it.

Two rules follow. Readers should open the file read-only with [`immutable=1`][uri] and move to the new
one by swapping a pointer, as RFC 0011 does. The file should never be in WAL mode, because a log left
from the old file could be applied to the new one.

## Consequences for the schema draft

- The state of a copy and its unique index are needed only for updates in place. With a rebuild they
  can go, and each list can have one row.
- One row for each name with a set number would save 17 to 22% of the file. Lookups in that form were
  not measured.

## Not verified

- A Raspberry Pi, an SD card or 32-bit ARM. Times there will be longer, and cold lookups much longer.
- Power loss, or a full disk.
- Lookups with real DNS traffic, where a few names are asked for again and again.
- What the RFC 0011 file costs in finished code. The version measured was minimal: it had checksums on
  its buckets, a filter and sets of lists, but no limits on partition size and no checksum on its header.
- The first lookup run at 2M in the container was killed for using too much memory. The test program
  caused that by choosing its sample names in a large map, and it was run again with the names prepared.

## Sources

- [SQLite: PRAGMA statements][pragma]
- [SQLite: how to corrupt a database file][corrupt]
- [SQLite: URI filenames][uri]
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite)

[tif]: https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/tif-onlydomains.txt
[ultimate]: https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/ultimate-onlydomains.txt
[gambling]: https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/gambling-onlydomains.txt
[oisd]: https://big.oisd.nl/domainswild2
[nsfw]: https://nsfw.oisd.nl/domainswild2
[1hosts]: https://raw.githubusercontent.com/badmojr/1Hosts/master/Lite/domains.wildcards
[stevenblack]: https://raw.githubusercontent.com/StevenBlack/hosts/master/hosts
[pragma]: https://www.sqlite.org/pragma.html
[corrupt]: https://www.sqlite.org/howtocorrupt.html
[uri]: https://www.sqlite.org/uri.html
