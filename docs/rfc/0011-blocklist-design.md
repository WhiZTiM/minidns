# 0011: DNS blocklist design

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

Blocklists are subscribed by URL in the formats that Pi-hole accepts. Each list is streamed to disk
and never held in memory as text. All lists are compiled into one deduplicated file of 64-bit hashes,
partitioned into buckets. A lookup hashes the name, reads one small bucket and searches it. The
compiled file can be held in memory or read from the file system, so that two million names fit
comfortably within the memory goal. Every entry keeps a small integer that leads back to the lists it
came from.

## Motivation

Blocklists are by far the largest data in the system. Two million names as Go strings in a map would
take about 200 MB, which is most of the memory budget in [0002](0002-product-requirements.md). They
also arrive from the internet, so their size and content cannot be trusted.

## Proposal

### Overview

```mermaid
flowchart LR
    url["List URL"] -- "stream,<br/>fixed buffer" --> tmp["Temporary file"]
    tmp -- "decompress,<br/>normalise line by line" --> norm["Normalised list,<br/>stored compressed<br/>under its hash"]
    norm -- "hash" --> sort["Sort buffer of fixed size"]
    other["Other enabled lists"] --> sort
    sort -. "only if it is full" .-> runs["Temporary file<br/>of sorted runs"]
    runs -.-> comp
    sort -- "merge" --> comp["Compiled file:<br/>65,536 buckets<br/>of 8-byte entries"]
    comp -- "atomic swap" --> eng["DNS engine"]
    norm -. "exact line, for debugging" .-> ui["Which list blocked this?"]
    norm -. "chunks" .-> standby["Standbys"]
```

Every arrow reads and writes a stream. No step holds a whole list in memory.

### List formats

A subscription has a URL, a kind (block or allow) and a refresh interval, 24 hours by default. The
parser follows what Pi-hole's own list parser does, checked against its source. Each line is split at
white space and every piece is examined. The meaning of a name is Pi-hole's too:

| Piece | Meaning |
| --- | --- |
| `example.com` | The name, exactly, and not its subdomains |
| An IPv4 or IPv6 address, such as `0.0.0.0` | Skipped. This is how a hosts-file line `0.0.0.0 example.com` yields its name |
| `\|\|example.com^` in a list of kind block | The name and all its subdomains |
| `@@\|\|example.com^` in a list of kind allow | Allow the name and all its subdomains |
| `\|\|example.com^` in an allow list, or `@@\|\|example.com^` in a block list | Invalid, counted and not applied |

Matching a plain name exactly is what both Pi-hole ([source][ftl]) and AdGuard Home
([documentation][agh-syntax]) do, so a list blocks the same names here. Some lists of plain names, such as
HaGeZi `onlydomains` and OISD `domainswild2`, are meant to include subdomains and would block too little.
Their publishers offer the same lists as `||example.com^` rules, and the lists suggested in the UI use
those.

- A line that starts with `#`, `!`, `;` or `[` is a comment. Text after a `#` later in the line is
  dropped.
- A line with several names, such as `0.0.0.0 a.example.com b.example.com`, yields each of them.
- Lines with the markers of cosmetic browser rules (`##`, `#@#`, `#?#`, `#$#`, `#%#`) are skipped.
- Adblock rules with paths, options or wildcards inside the name cannot be expressed in DNS and are
  skipped and counted.
- Hosts lines for `localhost` and similar names are ignored.
- A plain name needs at least two labels, because a word on its own is more likely stray text than a
  top-level domain. A rule such as `||zip^` may have one.
- Names are lower-cased and stripped of a trailing dot. Invalid names are skipped and counted. Names that
  are not in ASCII form count as invalid for now: converting them needs `golang.org/x/text`, a new
  dependency.

The UI shows, for each list, how many lines were accepted, duplicated and skipped, by reason.

### Downloading within bounded memory

1. **Request** the URL with the stored `ETag` and `Last-Modified`, so an unchanged list costs one
   small request.
2. **Stream** the body to a temporary file through a fixed buffer of `sys.download.buffer_size`. The
   body is never read whole.
3. **Limit** the download by size and time. Both limits are settings.
4. **Decompress** as a stream if the server sent gzip, or the file is a `.gz`. The decompressed size is
   limited separately, so a small download cannot expand without bound.
5. **Normalise** line by line into a second file: one name per line with a flag for "and subdomains".
   Lines longer than a limit are skipped.
6. **Store** the normalised file compressed, under its content hash, and move it into place
   atomically.

A failed or truncated download keeps the last good copy. Only one list is downloaded at a time.

Keeping the normalised file is what allows a rebuild without downloading again, the transfer to
standbys in [0006](0006-clustering-data.md), and the search for the exact entry described below.
Storing it compressed is the default. A setting turns compression off, trading disk space for less CPU
on a slow board.

### Compiling

Compiling turns all enabled block lists into one file, and all enabled allow lists into a second file
of the same format. It reads each list as a stream, plain or gzip, with one list open at a time. It runs in
the background on one goroutine. Memory is bounded by a buffer of fixed size and not by the number of names.

1. **Hash.** Read each list line by line. Hash each name to 64 bits and put `(hash, subdomain flag, list
   number)` in the buffer.
2. **Sort.** When the buffer is full, sort it and drop duplicates. If that does not free a quarter of it,
   write it to a temporary file as a sorted run. A list that repeats one name millions of times never
   reaches the disk. If everything fits in the buffer, there is no temporary file.
3. **Measure.** Read the records in order, merging the runs, to count the entries of each bucket and to
   number the sets of lists. This gives the size and position of every section.
4. **Write.** Read them again, write the buckets and fill the filter, then write the sections before the
   buckets. Each byte of the file is written once.
5. **Swap.** Sync the file, rename it into place, open it, replace the reference in the engine's snapshot
   atomically, and close the old file once no query is using it. The blocklist and the allowlist are in
   one snapshot, so that a query never sees a new one with an old one.

That a list is sorted by name does not help, because the file is in order of hash.

The buffer is 1 MiB by default. A larger one makes compiling a little faster: with two million names,
32 MiB took 0.5 instead of 0.7 seconds of CPU, but 98 MB instead of 31 MB at the peak
([measurements][perf]). The temporary file can be placed in another directory, such as one in memory.

If one list cannot be read, compiling fails and names its subscription, and the file in use stays. The
caller then compiles with the last good copy of that list.

The hash is SipHash-2-4 with a random 128-bit key, new for each compiled file, so a name that collides with
a blocked name cannot be prepared in advance. The key is stored in the compiled file, which must
still be readable after a restart. Go's `hash/maphash` cannot be used, because its seeds cannot be
saved or recreated in another process. SipHash is not in the standard library. It is about fifty
lines, is written here and tested against the published vectors, and adds no dependency.

### Compiled file

All integers are big-endian, so that a hex dump reads as the values do. Offsets count from the start of the
file. They have 4 bytes, so a file cannot exceed 4 GiB. All checksums are CRC-32 (IEEE).

**Header,** 64 bytes:

| Offset | Size | Content |
| --- | --- | --- |
| 0 | 8 | Magic: `e4 02 33 78 ba 02 33 78` |
| 8 | 16 | Version: `Blocklist-DB-v00` |
| 24 | 4 | Number of entries |
| 28 | 4 | Number of buckets, always 65,536 |
| 32 | 4 | Offset of the bucket index |
| 36 | 4 | Number of sets |
| 40 | 2 | Number of lists |
| 42 | 1 | Size of the filter: 2 to this power in bytes, from 10 (1 KiB) to 24 (16 MiB) |
| 43 | 1 | Kind: 2 for an allowlist, 4 for a blocklist |
| 44 | 16 | Reserved, zero |
| 60 | 4 | Checksum of bytes 0 to 59 |

**Body,** from byte 64, loaded when the file is opened:

| Section | Content |
| --- | --- |
| Hash key | 16 bytes |
| Filter | A Bloom filter with 7 probes and at least 10 bits for each name |
| Lists | 16 bytes for each list: the start of the SHA-256 hash of its URL. The position is the list number, from 0 |
| Set ends | 4 bytes for each set: the offset where its members end. The first set starts after this section, and each other one where the previous one ends |
| Set members | 2 bytes for each: a list number |
| Bucket index | 65,537 offsets of 4 bytes. Bucket *n* is from offset *n* up to offset *n* + 1, and the last offset is the size of the file |
| Checksum | 4 bytes, of the body before it |

**Buckets** follow. Each is its entries in ascending order, then a checksum of the bucket's number (4 bytes)
and its entries. An empty bucket takes no space, so its two offsets are equal.

```mermaid
flowchart LR
    e["Entry in bucket 0x3fa2<br/>48-bit hash, subdomain flag, set 17"] --> st["Sets<br/>17 = lists 2 and 5"]
    st --> lt["Lists<br/>2 = subscription A<br/>5 = subscription B"]
    lt --> sub["Subscriptions in cluster.db,<br/>and their normalised files"]
```

The header and body checksums are checked when the file is opened, with its length. The checksum of a bucket
is checked when it is read, so damage that appears later is caught as well. There is none for the whole file,
because every byte is covered already.

**Subscriptions.** The hash of the URL leads from a list to its subscription, so the configuration needs no
number for it that could be used again for another list. The hashes are matched to the subscriptions once,
when the file is opened, and queries then use the list number. A list whose hash matches none, because it was
deleted or its URL changed, is ignored until the next compile.

**Buckets.** The top 16 bits of the hash select one of 65,536 buckets. With two million names a bucket
holds about 30 entries, which is about 250 bytes. The number of buckets is fixed, and only their sizes vary.
An empty file takes about 260 KB.

**Entries** are 8 bytes each, from the highest bit:

| Bits | Content |
| --- | --- |
| 48 | The rest of the hash. The top 16 bits are implied by the bucket |
| 1 | Whether the entry also matches subdomains |
| 15 | Set number |

Two million names take 16 MB, and the whole file about 21 MB.

**Deduplication and the way back.** A name that appears in five lists is stored once. Its set number
leads to the lists that contained it. Only combinations that occur are stored, and most names are on one
list: seven real lists with two million names had 58 sets. The sets are not on the query path beyond one
array read, to check whether any of those lists applies to the client.

**Running out of set numbers.** There are 32,768. Set *n* is always list *n* on its own. When no number is
left, or the sets take more than a fixed amount of memory, a name on a new combination gets one entry for
each of its lists. The file grows, but compiling does not fail and the format is the same.

### Lookup

For a query name such as `a.b.example.com`:

1. Test the full name. An entry of either kind is a match.
2. Test each parent, `b.example.com` then `example.com`. Only an entry that matches subdomains counts.
3. For each candidate, hash it, select the bucket from the top 16 bits and binary search the bucket
   for the remaining 48 bits.
4. A name can have two entries with the same hash: one exact and one for subdomains, each with its
   own set of lists. All entries with the matching 48 bits are examined before moving to the parent.
5. On a match, read the set and check whether any of its lists applies to this client. If not,
   continue.

The allow file is consulted in the same way before anything is blocked. A match there for a list that
applies to the client means the name is not blocked by subscribed lists. It is only needed once the
blocklist has matched, so most queries never read it. That includes a match on a CNAME target: the name that
was asked for is looked up in the allow file then, because [0010](0010-dns-engine.md) does not block the
target of an allowed name.

```mermaid
flowchart TB
    n["Candidate name,<br/>starting with the full query name"] --> h["64-bit keyed hash"]
    h --> f{"Filter, in memory:<br/>possibly present?"}
    f -- "no" --> next
    f -- "yes" --> bkt["Top 16 bits select the bucket.<br/>Read it from memory or from the file"]
    bkt --> bs{"Binary search for<br/>the other 48 bits"}
    bs -- "not found" --> next
    bs -- "found" --> kind{"Full name, or entry<br/>matches subdomains?"}
    kind -- "no" --> next
    kind -- "yes" --> set{"Set ID: any of its lists<br/>applies to this client?"}
    set -- "yes" --> blocked["Blocked"]
    set -- "no" --> next{"Parent name left?"}
    next -- "yes, strip one label" --> n
    next -- "no" --> pass["Not blocked"]
```

The filter is used in both modes described below. In memory it more than halves the time for a name that
is not listed.

False matches: two names can share a hash, which would block a site that is on no list. With 64 bits
and two million names this is about 1 in 2 trillion queries, assuming four candidate names for each
query.

### In memory or on the file system

The compiled file is laid out so that it can be used in either way. `dns.blocklist.storage` chooses:

| Mode | How buckets are read | Memory for 2,000,000 names |
| --- | --- | --- |
| `memory` | All buckets are loaded into the heap, as one array with no pointers | About 21 MB |
| `file` | Buckets are read from the file on demand | About 4.5 MB: the filter, the bucket index and the sets |
| `auto` | `memory` if it fits the budget, otherwise `file` | |

Measured on an Apple M4 Pro with one million names and the file cached, a lookup of a listed name takes about
0.12 µs in memory and 0.44 µs from the file, and one of a name not listed 0.09 µs in both
([measurements][perf]).

In `file` mode:

- The **filter** in memory answers "certainly not present" for at least 99 in 100 candidate names that
  are not on a list. A query tests several candidates, so at most 3 or 4 in 100 queries for names that
  are not blocked read the file, and every query for a blocked name does. The latency goals hold in this mode only while the operating system has those pages in
  memory.
- A name that passes the filter costs one read of one bucket, a few hundred bytes at a known offset.
- The operating system's page cache holds whatever else fits and gives it up under pressure, which is
  the point of this mode.
- Reads are ordinary file reads and not a memory map, so a failing SD card gives an error that can be
  handled and not a crash.
- If a read or a bucket's checksum fails, the name is treated as not blocked, the failure is counted
  and the assertion `blocklist.read` fails. DNS keeps working.

During a swap both the old and new files exist. In `file` mode this costs disk and not memory.

Names allowed and blocked by hand are few. They are kept as text in memory and are not part of the
compiled files. How they, subscribed allowlists and subscribed blocklists rank against each other is
in [0010](0010-dns-engine.md).

### Which list blocked this name?

This is for a person debugging, and is not on the query path.

1. Look the name up as above to get the set ID.
2. Read the set table to get the list numbers, then the list table to get the subscriptions.
3. If the user wants the exact line, search those lists' normalised files for the name and its
   parents. A hash cannot be turned back into a name, so this step reads the files.

Steps 1 and 2 are immediate. Step 3 takes as long as decompressing the lists concerned.

### Limits

Every size is bounded: download size, decompressed size, line length, names in total and the number of
lists. A user can add up to 1,024 lists, block and allow lists together. Users with about 300 have been
seen, and the format allows 32,768 in each file. Exceeding a limit rejects that list and keeps the previous copy, and
never affects the other lists.

## Alternatives

- **Go map of names:** the simplest, but about 12 times the memory of hashes
  ([measurements](../agent-research/2026-12-26-002-blocklist-structures.md): 103 MB against 8.3 MB for
  one million names).
- **Shorter stored hashes:** 32 bits after the bucket number halve the size, but would wrongly block
  about 1 in 70 million queries with one million names. A false match is very hard for a user to
  diagnose.
- **Lookups in SQLite, as in Pi-hole:** little memory and exact names, but every query would go
  through the database, and importing one million names took 3.3 seconds and 35 MB of file in the
  earlier measurements.
- **Blocklists in `bbolt`:** importing one million unsorted names used 401 MB of memory and produced a
  131 MB file.
- **A memory-mapped file.** Simpler than explicit reads, but an I/O error on a mapped page stops the
  process.
- **A trie of reversed labels.** Supports subdomain matching directly, but takes several times the
  memory of hashes.
- **One entry for each list a name is on, and no sets.** Simpler, and lists overlapped little in the
  [measurements][sqlite], at 1.15 to 1.23 lists for each name. But the file grows with every list that
  repeats others. It is what the compiler falls back to when set numbers run out.
- **256 partition files** by the top bits of the hash, sorted one at a time. It always writes every record
  to disk, even for a short list.
- **Blocklist and allowlist in one file.** One lookup instead of two, but a change to a short allowlist would
  compile everything again.
- **A setting on each list to include subdomains.** It would help with lists of plain names that mean it.
  Pi-hole's list table has none. It can be added later without changing the format.
- **A small number for each subscription, kept in `cluster.db`.** 2 bytes instead of 16 for each list, but the
  number must never be used again, even after the database is restored.
- **A set of lists as a bit mask in each entry.** Limits the number of lists to the width of the mask
  and wastes space when most names are on one list.

## Open questions

1. Should `auto` choose `file` below a fixed amount of system memory, or only when the blocklist
   exceeds its budget?
2. `file` mode has not been measured on an SD card, or on a Raspberry Pi.
3. Should `@@||example.com^` inside a blocklist be honoured as an exception, as AdGuard Home does?
   Pi-hole counts it as invalid, and this RFC follows Pi-hole.
4. Is one global compiled file right, or one per list so that a single list can be updated without
   recompiling the rest? One file gives deduplication and one lookup per name.
5. Regular-expression lists, which Pi-hole supports, are not covered.

[ftl]: https://github.com/pi-hole/FTL/blob/master/src/database/gravity-db.c
[agh-syntax]: https://github.com/AdguardTeam/KnowledgeBaseDNS/blob/master/docs/general/dns-filtering-syntax.md
[perf]: ../agent-research/2026-12-31-001-compiled-blocklist-performance.md
[sqlite]: ../agent-research/2026-12-30-001-blocked-names-in-sqlite.md
