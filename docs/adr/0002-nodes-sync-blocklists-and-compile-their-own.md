# 0002: Nodes sync blocklists and compile their own file

- Status: Proposed
- Date: 2026-12-31

## Context

Every node of a cluster must block the same names. The names come from lists on the internet, and each
node answers queries from a compiled file of hashes that
[RFC 0011](../rfc/0011-blocklist-design.md) describes and `app/internal/blocklist` implements.

[RFC 0006](../rfc/0006-clustering-data.md) proposes that nodes exchange the lists and that each compiles
its own file. Now that the compiler exists, the other choice could be measured: the primary compiles
once and sends the compiled file. The
[comparison](../agent-research/2026-12-31-003-blocklist-sync-lists-or-compiled.md) has the measurements
and their limits. With seven lists and 2.03 million names:

| | Lists | Compiled file |
| --- | --- | --- |
| Sent for a first sync | 16.3 MB | 23.1 MB |
| CPU on the standby after the transfer | about 0.95 s | 0.02 s |
| Written to the standby's disk | 65 MB | 23 MB |
| Peak memory on the standby | 18 to 25 MB | 16 to 21 MB |

These are from a container with one CPU and 64 MiB on a fast machine. On a Raspberry Pi 3, compiling
may take half a minute, which is an estimate.

## Decision

Nodes exchange the lists, and each node compiles its own file.

1. **Only the primary downloads** a list from its host.
2. **The primary normalises it** to one name on each line, compresses it, and stores it under the hash of
   its content.
3. **The primary announces it** with a `list_manifest` item for the subscription, which holds that hash.
   The item reaches the other nodes as any change to the configuration does.
4. **A standby that lacks a file with that hash fetches it** from another node, never from the list's
   host, and checks the hash.
5. **Each node compiles its own file** from its copies of the lists, with its own hash seed.

The compiled file is never sent between nodes.

## Alternatives considered

- **Send the compiled file, and no lists.** Cheapest for the standby, as the table shows. But a standby
  would hold no lists. After it becomes primary it could not compile. No node but the primary could show
  the line of a list that blocked a name, or rebuild a damaged file without the primary.
- **Send both.** The standby keeps the lists and skips compiling. This saves seconds of work that runs in
  the background while the old file still answers queries. It costs a second transfer, more to send
  than either alone, one hash seed shared by all nodes, and nodes that must agree on the format of the
  compiled file while they are upgraded one at a time.
- **Send only the buckets of the compiled file that changed.** Hashing spreads changes evenly: 49 to 99%
  of the buckets changed each day in the measurements, and all of them when the seed changes, as it
  does at every compile today.
- **Each node downloads its own lists.** Nothing to transfer, but nodes block differently when one
  download fails or a list changes between two fetches. RFC 0006 already set this aside.

## Consequences

- A node that becomes primary has all it needs to carry on. Every node can show the line that blocked a
  name and rebuild its own file.
- Each node keeps its own hash seed, so learning one node's seed does not help against the others.
- Nodes of different versions can share lists, because a normalised list is plain text. The format of
  the compiled file can change without all nodes changing together.
- Every node pays for compiling: CPU, and about three times the disk writes of receiving the compiled
  file. On a small board with an SD card this is the main cost of the decision. If compiling proves too
  slow on a real Raspberry Pi 3, sending the compiled file as well is the alternative to look at again.
- Sending whole lists is wasteful from day to day. Five of the seven lists changed on every day
  measured, which is about 15 MB a day for each standby, while the lines that changed are under 1 MB.
  Sending only the changed lines fits this decision and can be added later without changing it.
- The normalised file stored under its hash does not exist yet: the compiler reads lists as they were
  downloaded. It has to be built before nodes can exchange lists.
- How the file travels is not decided here. The measurements favour an HTTP `GET` with `Range` over the
  cluster's JSON messages, which add 34% to binary content.
- Not tested: a real Raspberry Pi, a sync while queries are answered, several standbys at once, and a
  transfer that is interrupted.
