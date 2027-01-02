# 0001: Core server design, overview

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

minidns is a single Go binary that answers DNS for a home or homelab. It forwards queries to upstream
resolvers after applying custom zones, per-client rules and blocklists, and it can run as a cluster of
one primary and one or more standbys.

This RFC states the goals and the shape of the system. The detail lives in the RFCs listed under
"Document map", and each of those can be discussed and accepted separately.

## Motivation

The first draft of this RFC covered the query path, storage, clustering and the wire protocol in one
document. That made it hard to review and hard to change one part without rereading the rest. This
version keeps only what every other document depends on.

## Proposal

### Goals

- **Availability of DNS.** If DNS stops, the network appears to be down. Answering queries never
  depends on another node, the web UI or a disk write.
- **Small footprint.** It runs well on a Raspberry Pi 3, and stays within 256 MB of memory with two
  million blocked names. Binary size, dependencies and SD card wear all count.
  See [0002](0002-product-requirements.md).
- **Ad and tracker blocking** from lists in the formats that Pi-hole accepts.
- **Custom zones and split horizon.** A record can resolve differently depending on the client's
  address.
- **Native clustering.** Two small machines form a useful cluster without extra services.
- **Simple recovery.** One person can understand, back up and repair it. The system heals itself where
  it safely can, and says clearly what is wrong where it cannot.

### Non-goals

- Full recursion from the root servers.
- Public authoritative hosting, zone transfers and dynamic updates.
- DHCP.
- Always-available writes. Configuration changes may be refused for a short time, for example while a
  primary is being chosen, as long as the cluster recovers and the error says why.
- Large clusters. The limit is eight nodes.
- High write rates. Configuration changes are small and rare, and the API is not expected to exceed
  100 requests per second.

Serving DoT to clients is planned for v2, and serving DoH and local DNSSEC validation for v4. None of
them is in the first versions.

### Clustering in brief

```mermaid
flowchart TB
    clients["DNS clients<br/>(given every node's address by DHCP)"]
    admin["Browser or script"]

    subgraph cluster["Cluster, 1 to 8 nodes"]
        direction LR
        p["Node A, weight 200<br/><b>primary</b><br/>accepts writes"]
        s1["Node B, weight 100<br/>standby"]
        s2["Node C, weight 50<br/>standby"]
        p -- "sync" --> s1
        p -- "sync" --> s2
    end

    clients -- "DNS, answered locally" --> p
    clients -- "DNS, answered locally" --> s1
    clients -- "DNS, answered locally" --> s2
    admin -- "API on any node" --> s2
    s2 -. "routed to the primary" .-> p
    p --> up["Upstream resolvers"]
    s1 --> up
    s2 --> up
```

- A cluster has one to eight nodes: one primary and up to seven standbys. During a network split each
  side may have its own primary until the split heals.
- Each node has a weight, as in keepalived. Among the nodes that can reach each other, the eligible
  one with the highest weight is the primary.
- Every node answers DNS queries from its own copy of the data, whatever the state of the cluster.
- Every node accepts API requests. Requests are routed to the primary by default. A request header
  can ask for a read to be served by the node that received it, or by a named node. Writes always go to
  the primary.
- Writes are refused while there is no primary.
- Every node keeps a link to every other node.
- Every change is an entry in one journal, which standbys follow in order.
- After a network split, one primary stays. It makes the other side's changes again where nothing is
  in their way, sets the rest aside in a list, and tells the operator.

See [0005](0005-clustering-design.md), [0006](0006-clustering-data.md) and
[0007](0007-cluster-health.md).

### Document map

| RFC | Subject |
| --- | --- |
| [0002](0002-product-requirements.md) | Product requirements, user journeys, compute goals and delivery phases |
| [0003](0003-core-architecture.md) | Architectural blocks and how they fit together |
| [0004](0004-configuration.md) | What is stored, static and dynamic configuration, node overrides |
| [0005](0005-clustering-design.md) | Roles, election, write routing, links, healing and halting |
| [0006](0006-clustering-data.md) | The journal, how standbys follow it, copies of the database, healing after a split |
| [0007](0007-cluster-health.md) | Assertions, health levels and safe mode |
| [0008](0008-api-design.md) | HTTP API paths, headers and envelope |
| [0009](0009-ui-design.md) | Web UI |
| [0010](0010-dns-engine.md) | Query pipeline, rules, wildcards, caches, upstreams and tables |
| [0011](0011-blocklist-design.md) | List formats, bounded-memory download, deduplication and lookup |
| [0012](0012-dns-feature-priorities.md) | DNS features and RFCs in priority order |
| [0013](0013-administration.md) | Users, roles and permissions |
| [0014](0014-development-and-testing.md) | Code design principles, test tiers and the cluster wire format |
| [0015](0015-cluster-simulation-harness.md) | Simulating clusters, link failures and time |
| [0016](0016-failure-modes.md) | Failure modes and what compensates for each |

### Decisions that need an ADR

Each of these is proposed in the RFC named, and becomes an ADR once that RFC is accepted.

| Decision | Proposed | RFC |
| --- | --- | --- |
| DNS library | `codeberg.org/miekg/dns` (v2), pinned | [0010](0010-dns-engine.md) |
| Configuration storage | SQLite | [0004](0004-configuration.md) |
| Blocklist storage | Hashed, partitioned file outside the database, with a hand-written SipHash | [0011](0011-blocklist-design.md) |
| Clustering model | One primary chosen by weight, no quorum, every node linked to every node | [0005](0005-clustering-design.md) |
| Cluster wire format | JSON frames, binary frames for bulk data, no gRPC | [0014](0014-development-and-testing.md) |
| UI framework | Not chosen | [0009](0009-ui-design.md) |

## Alternatives

- **One document.** Rejected for the reasons under "Motivation".
- **ADRs only.** Most of these designs are still open, and an ADR records a decision that has been
  made.

## Open questions

Each RFC lists its own. Two cut across all of them:

1. The first draft chose `bbolt` for configuration because it adds 0.26 MB to the binary, against
   4.26 MB for SQLite. This revision proposes SQLite. [0004](0004-configuration.md) gives the reasons,
   and the choice should be confirmed before any storage code is written.
2. Is 256 MB a ceiling for the process, or a budget that should leave room for the operating system on
   a 1 GB board? [0002](0002-product-requirements.md) treats it as a ceiling.

## Review

These RFCs were reviewed for correctness, product cohesion and UI design. What was applied, and the
questions left for the maintainer, are in
[the review decisions](../agent-plans/2026-12-26-001-rfc-review-decisions.md).

## Next steps

Review [0002](0002-product-requirements.md) and [0003](0003-core-architecture.md) first, because the
others depend on them. Then build in the order of the phases in 0002. Two parts should be in place from
the first version, because adding them later would mean migrations: configuration stored as items
with a journal of changes, and the API envelope. A single node is a cluster of one.
