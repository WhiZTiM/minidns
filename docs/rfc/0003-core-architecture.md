# 0003: Core architecture

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

minidns is one process made of a small number of blocks: DNS listeners, the DNS engine, the blocklist
store, the configuration store, the cluster layer, the HTTP API with the embedded UI, and health. This
RFC names the blocks, says what each owns and how they depend on each other. The inside of each block
is described in its own RFC.

## Motivation

The blocks need fixed boundaries before any of them is designed in detail, so that the query path stays
independent of everything that can fail or be slow.

## Proposal

### System context

This is the C4 "context" level: minidns as one box, and what it talks to.

```mermaid
C4Context
    title System context
    Person(admin, "Administrator", "Runs the home network or homelab")
    Person(member, "Household member", "Looks up why a site is blocked, may allow it")
    System_Ext(devices, "Client devices", "Phones, laptops, TVs, servers, VPN clients")
    System_Ext(router, "Router", "Hands out the DNS server addresses by DHCP")
    System(minidns, "minidns", "One node or a cluster of up to eight. Blocks, answers local names, forwards the rest")
    System_Ext(upstream, "Upstream resolvers", "Public or ISP resolvers, a VPN's resolver")
    System_Ext(lists, "Blocklist hosts", "Serve lists over HTTPS")
    Rel(admin, minidns, "Configures", "HTTPS, UI or API")
    Rel(member, minidns, "Views, allows names", "HTTPS, UI")
    Rel(router, devices, "Announces minidns as DNS server", "DHCP")
    Rel(devices, minidns, "Queries", "DNS, UDP and TCP 53")
    Rel(minidns, upstream, "Forwards queries", "UDP, TCP, DoT, DoH")
    Rel(minidns, lists, "Downloads lists", "HTTPS")
    UpdateLayoutConfig($c4ShapeInRow="3", $c4BoundaryInRow="1")
```

### Blocks

This is the C4 "container" level, inside one node. Every node in a cluster runs all of it.

```mermaid
C4Container
    title Inside one minidns process
    System_Ext(devices, "Client devices", "")
    Person(admin, "Administrator", "")
    System_Ext(upstream, "Upstream resolvers", "")
    System_Ext(peers, "Other minidns nodes", "")

    System_Boundary(node, "minidns process") {
        Container_Boundary(qp, "Query path: reads snapshots only") {
            Container(lis, "Listeners", "UDP, TCP, later DoT and DoH", "Sockets, client access control, parsing")
            Container(eng, "DNS engine", "Go", "Rules, zones, filters, cache, upstream groups")
            ContainerDb(bl, "Blocklist store", "Compiled file", "Hashed, deduplicated names")
        }
        Container_Boundary(cp, "Control path") {
            Container(api, "HTTP API and UI", "net/http, embedded files", "Authentication, roles, request routing")
            ContainerDb(cfg, "Configuration store", "SQLite", "Items, their journal and the API's index")
            Container(clu, "Cluster", "TLS, port 6813", "Election, links, sync, relay")
            Container(hl, "Health", "Go", "Assertions, safe mode")
        }
    }

    Rel(devices, lis, "DNS queries")
    Rel(lis, eng, "Client address and query")
    Rel(eng, bl, "Lookups")
    Rel(eng, upstream, "Forwards")
    Rel(admin, api, "HTTPS")
    Rel(api, cfg, "Writes, on the primary")
    BiRel(api, clu, "Routes requests")
    Rel(clu, cfg, "Stores what the journal delivers")
    BiRel(clu, peers, "Heartbeats, journal entries")
    Rel(cfg, eng, "New snapshot, swapped atomically")
    Rel(hl, eng, "Observes")
    Rel(hl, clu, "Eligibility, revert")
    UpdateLayoutConfig($c4ShapeInRow="3", $c4BoundaryInRow="1")
```

The snapshot is the only way configuration reaches the query path. Nothing on the query path calls
back into the control path while answering.

| Block | Owns | RFC |
| --- | --- | --- |
| Listeners | Sockets, client access control, message parsing | [0010](0010-dns-engine.md) |
| DNS engine | The query pipeline, cache and upstream groups | [0010](0010-dns-engine.md) |
| Blocklist store | Downloading, compiling and looking up lists | [0011](0011-blocklist-design.md) |
| Configuration store | All dynamic configuration, as items with a journal in SQLite | [0004](0004-configuration.md), [0006](0006-clustering-data.md) |
| Cluster | Membership, election, links, sync and request relay | [0005](0005-clustering-design.md) |
| HTTP API | Authentication, authorisation, routing to the right node | [0008](0008-api-design.md), [0013](0013-administration.md) |
| UI | Static files embedded in the binary, using only the API | [0009](0009-ui-design.md) |
| Health | Assertions, node health, safe mode | [0007](0007-cluster-health.md) |

### Rules between blocks

- **The query path reads snapshots.** Configuration and blocklists are immutable in memory. An update
  builds a new snapshot and swaps it in atomically, so queries take no lock and never see a
  half-applied change. The engine never calls the configuration store, the cluster or the API while
  answering.
- **Dependencies point one way.** The engine knows nothing about clustering or HTTP. The cluster layer
  moves journal entries and does not interpret DNS data. Changes made by users reach the
  configuration store only through the API on the primary. A standby stores what the primary's
  journal delivers.
- **Every write is validated as a whole** before a snapshot is built from it. If the result is invalid,
  the node keeps the last valid snapshot and reports the problem.
- **Boundaries to the outside are interfaces**: clock, network transport, file system and randomness.
  This is what makes simulation possible. See [0014](0014-development-and-testing.md).
- **Only a few packages import the DNS library**: the listeners, the upstream clients and message
  handling. Everything else uses our own types or `net/netip`.

### Features and where they live

```mermaid
flowchart TB
    subgraph who["Who is asking"]
        cl["Client group<br/>named addresses and CIDRs"]
    end
    subgraph local["Answered locally"]
        zone["Zone"] --> rec["Record"] --> ans["Answers, in order,<br/>each for some clients or for all"]
    end
    subgraph block["Blocking"]
        sub["List subscriptions"] --> comp["Compiled blocklist<br/>and allowlist"]
        names["Names allowed or<br/>blocked by hand"]
    end
    subgraph fwd["Forwarding"]
        rule["Routing rule<br/>by domain, client or both"] --> grp["Upstream group<br/>with a strategy"] --> up["Upstreams<br/>UDP, TCP, DoT, DoH"]
    end
    cl -. "condition on" .-> ans
    cl -. "scope of" .-> sub
    cl -. "scope of" .-> names
    cl -. "condition on" .-> rule
```

Client groups are the one concept that every other feature refers to when behaviour depends on the
client.

- **Several upstreams.** Upstreams are arranged in groups. A group has a strategy for choosing among
  its members and for failing over. Rules choose a group by queried domain, by client, or both.
  Upstreams are reached over UDP, TCP, DoT or DoH.
- **Blocklists and allowlists.** Subscribed lists are compiled into deduplicated structures shared by
  all clients. Each list says which clients it applies to.
- **Custom zones.** A zone holds records for a domain, including wildcards. A custom record always wins
  over blocking and over upstreams. Names in the domain that have no record are looked up as usual
  unless the zone says otherwise.
- **Split horizon by client address.** A record can carry answers for some clients, chosen by the
  client's IP address or CIDR. There are no separate copies of a zone for each view. Client
  addresses can be grouped into named client groups so that an answer does not repeat them.
- **Clustering.** Every node runs every block. The cluster layer only decides which node accepts writes
  and keeps the configuration stores in step.
- **DoT and DoH for clients, later.** A listener is a small adapter that turns a transport into
  `(client address, query)` and writes back the answer. Adding DoT or DoH means adding a listener and
  certificate handling, with no change to the engine. The engine must not assume UDP limits or that the
  client address is the socket's peer.

### Process layout

One process and one data directory:

```
data/
  cluster.db        configuration items and their journal (SQLite)
  local.db         statistics and other node-local state (SQLite)
  node.key, node.crt
  lists/           downloaded lists and the compiled blocklist
  querylog/        optional, size-capped
```

`local.db` is separate so that losing or deleting it cannot affect configuration.

## Alternatives

- **Views as full copies of configuration**, as in the first draft and in BIND. Each view had its own
  records, lists and upstreams. Rules on records and lists express the same thing with less
  duplication, and match how people describe the need: "this name is different for these clients".
- **Separate processes** for DNS and for the API. This protects DNS from an API crash, but doubles the
  operational surface and needs a protocol between the two. Snapshots give most of the isolation.
- **Plugins**, as in CoreDNS. Flexible, but the pipeline order is part of the product's behaviour and
  should not vary between installations.

## Open questions

1. Should the API and UI be able to listen on a different address from DNS by default, so that guests
   on the network can resolve names but not reach the UI?
2. Is one `cluster.db` for both items and derived DNS tables right, or should derived tables live in
   memory only? See [0010](0010-dns-engine.md).
