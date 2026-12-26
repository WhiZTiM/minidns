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
    norm -- "hash and scatter" --> parts["256 partition files"]
    other["Other enabled lists"] --> parts
    parts -- "sort and merge,<br/>one partition at a time" --> comp["Compiled file:<br/>65,536 buckets<br/>of 8-byte entries"]
    comp -- "atomic swap" --> eng["DNS engine"]
    norm -. "exact line, for debugging" .-> ui["Which list blocked this?"]
    norm -. "chunks" .-> standby["Standbys"]
```

Every arrow reads and writes a stream. No step holds a whole list in memory.

### List formats

A subscription has a URL, a kind (block or allow) and a refresh interval, 24 hours by default. The
parser follows what Pi-hole's own list parser does, checked against its source. Each line is split at
white space and every piece is examined:

| Piece | Meaning |
| --- | --- |
| `example.com` | The name, exactly |
| An IPv4 or IPv6 address, such as `0.0.0.0` | Skipped. This is how a hosts-file line `0.0.0.0 example.com` yields its name |
| `\|\|example.com^` in a list of kind block | The name and all its subdomains |
| `@@\|\|example.com^` in a list of kind allow | Allow the name and all its subdomains |
| `\|\|example.com^` in an allow list, or `@@\|\|example.com^` in a block list | Invalid, counted and not applied |

- A line that starts with `#`, `!`, `;` or `[` is a comment. Text after a `#` later in the line is
  dropped.
- A line with several names, such as `0.0.0.0 a.example.com b.example.com`, yields each of them.
- Lines with the markers of cosmetic browser rules (`##`, `#@#`, `#?#`, `#$#`, `#%#`) are skipped.
- Adblock rules with paths, options or wildcards inside the name cannot be expressed in DNS and are
  skipped and counted.
- Hosts lines for `localhost` and similar names are ignored.
- Names are lower-cased, stripped of a trailing dot and converted to ASCII form. Invalid names are
  skipped and counted.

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
of the same format. It runs in the background on one goroutine, pausing between partitions when
queries are waiting. Its memory use is bounded by the limit on a partition, and not by the number of
names.

1. **Scatter.** Read each normalised file line by line. Hash each name to 64 bits and append
   `(hash, flag, list number)` to one of 256 temporary files, chosen by the top 8 bits of the hash.
2. **Sort and merge.** Load one temporary file at a time, sort it, and merge entries with the same hash
   and flag into one entry with the set of lists that contained it. With two million names a
   temporary file holds about 8,000 entries. A temporary file larger than a fixed limit is not loaded
   whole: it is sorted in pieces that are then merged. Duplicates all land in the same file, so
   without this a list that repeats one name millions of times would defeat the bound.
3. **Write** the entries to the compiled file, bucket by bucket, and build the filter described below.
4. **Swap.** Open the new file, replace the reference in the engine's snapshot atomically, and delete
   the old file once no query is using it.

The hash is SipHash-2-4 with a random 128-bit key chosen by each node, so a name that collides with
a blocked name cannot be prepared in advance. The key is stored in the compiled file, which must
still be readable after a restart. Go's `hash/maphash` cannot be used, because its seeds cannot be
saved or recreated in another process. SipHash is not in the standard library. It is about fifty
lines, is written here and tested against the published vectors, and adds no dependency.

### Compiled file

```
header        magic, format version, hash key, entry count, bucket count, checksum of the header
list table    list number -> subscription
set table     set ID -> sorted list numbers
filter        about 10 bits for each entry
bucket index  65,536 offsets
buckets       entries, sorted within each bucket, each bucket followed by its checksum
```

```mermaid
flowchart LR
    e["Entry in bucket 0x3fa2<br/>48-bit hash, subdomain flag, set ID 17"] --> st["Set table<br/>17 = lists 2 and 5"]
    st --> lt["List table<br/>2 = subscription A<br/>5 = subscription B"]
    lt --> sub["Subscriptions in config.db,<br/>and their normalised files"]
```

Every section has a checksum, checked when the file is opened. Each bucket has its own, checked when
it is read, so damage that appears later is caught in `file` mode as well.

**Buckets.** The top 16 bits of the hash select one of 65,536 buckets. With two million names a bucket
holds about 30 entries, which is about 250 bytes.

**Entries** are 8 bytes each:

| Bits | Content |
| --- | --- |
| 48 | The rest of the hash. The top 16 bits are implied by the bucket |
| 1 | Whether the entry also matches subdomains |
| 15 | Set ID |

Two million names take 16 MB.

**Deduplication and the way back.** A name that appears in five lists is stored once. Its set ID
points into the set table, which lists the list numbers that contained it. Most names are on one list
and popular combinations repeat, so the number of distinct sets is small. The set table is not on the
query path beyond one array read, to check whether any of those lists applies to the client.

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

The allow file is consulted first, in the same way. A match there for a list that applies to the
client means the name is not blocked by subscribed lists.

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

The filter exists only in `file` mode, described below.

False matches: two names can share a hash, which would block a site that is on no list. With 64 bits
and two million names this is about 1 in 2 trillion queries, assuming four candidate names for each
query.

### In memory or on the file system

The compiled file is laid out so that it can be used in either way. `dns.blocklist.storage` chooses:

| Mode | How buckets are read | Memory for 2,000,000 names |
| --- | --- | --- |
| `memory` | The whole file is loaded into the heap, as one array with no pointers | About 17 MB |
| `file` | Buckets are read from the file on demand | About 3 MB: the bucket index, the set table and the filter |
| `auto` | `memory` if it fits the budget, otherwise `file` | |

In `file` mode:

- A **filter** in memory, about 10 bits for each entry, answers "certainly not present" for about 99
  in 100 candidate names that are not on a list. A query tests several candidates, so roughly 3 or 4
  in 100 queries for names that are not blocked read the file, and every query for a blocked name
  does. The latency goals hold in this mode only while the operating system has those pages in
  memory.
- A name that passes the filter costs one read of one bucket, a few hundred bytes at a known offset.
- A small cache keeps recently read buckets.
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

Every size is bounded by a setting: download size, decompressed size, line length, names per list and
names in total. Exceeding a limit rejects that list and keeps the previous copy, and never affects the
other lists.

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
- **A set of lists as a bit mask in each entry.** Limits the number of lists to the width of the mask
  and wastes space when most names are on one list.

## Open questions

1. Should `auto` choose `file` below a fixed amount of system memory, or only when the blocklist
   exceeds its budget?
2. The earlier measurements found a Bloom filter not worth adding when everything is in memory. In
   `file` mode it should matter, but this has not been measured on an SD card.
3. With 15 bits there can be 32,768 distinct sets of lists. If a configuration exceeds that, the
   compiler could fall back to wider entries. Is that worth building now?
4. The formats above were checked against Pi-hole's list parser. That a plain name matches exactly at
   query time, and not its subdomains, was not checked there and should be before the parser is
   written.
5. Should `@@||example.com^` inside a blocklist be honoured as an exception, as AdGuard Home does?
   Pi-hole counts it as invalid, and this RFC follows Pi-hole.
6. Is one global compiled file right, or one per list so that a single list can be updated without
   recompiling the rest? One file gives deduplication and one lookup per name.
7. Regular-expression lists, which Pi-hole supports, are not covered.
