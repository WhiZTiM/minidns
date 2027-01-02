# 0002: Product requirements

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

This RFC describes who minidns is for, what they do with it, the compute limits it must respect and
the order in which it is delivered. It is the reference for deciding whether a design in another RFC
is good enough.

## Motivation

Design choices such as a file-backed blocklist or a cluster without quorum only make sense against
stated limits and journeys. Without them, each RFC would argue from its own assumptions.

## Proposal

### Users

- **The administrator** of a home network or homelab. They run one to eight small machines, are
  comfortable with a web UI and a shell, and do not want to maintain the DNS server week to week.
- **Other members of the household**, who may be given an account to see what was blocked or to allow
  a site, without being able to break the network.
- **Clients** on the network, which only ever see DNS answers.

### End goal

A person can install minidns on two small machines, point their router at both, and then forget about
it. Ads and trackers are blocked, local names resolve, and either machine can fail or be upgraded
without anyone in the house noticing. When something does need attention, the UI says what and why.

### Journeys

| Journey | What it looks like |
| --- | --- |
| First install | Download one binary or image and start it. Open the UI, enter the setup code that the node printed, create the root user, choose upstreams. DNS works before any further setup. |
| Use it | Set the node's address as the DNS server in the router's DHCP settings. |
| Block ads | Pick from suggested lists or paste a URL. The UI shows download progress, the number of names and memory used. |
| Why is this blocked? | Search a name. The UI shows whether it is blocked, which lists contain it, the matching line, and offers to allow it. |
| Allow a site | Allow a name, for everyone or for some clients. It takes effect in seconds. |
| Is it the blocker? | Pause blocking for a few minutes and try the site again. Blocking comes back by itself. |
| Local name | Create a zone such as `home.example.com` and add records, including wildcards. |
| Split horizon | Give a record an answer for some clients: clients in `192.0.2.0/25` get one address and everyone else gets another. |
| Different upstreams | Send a domain, or some clients, to a different group of upstreams. |
| Add a node | On the first node, generate a cluster key with one command, put it in `config.yaml` and restart. Install minidns on a second machine with the same key. A fresh node is ready to be joined, and one that was already set up can be opened for joining by root. Add its address in the UI of the first. It takes the cluster's configuration in place of its own, syncs and starts answering. |
| A standby fails | Clients use the other DNS server. The UI shows the node as unreachable. Nothing else changes. |
| The primary fails | The standby with the highest weight takes over within seconds. Writes are refused during the change, with a clear message. |
| A split heals | One primary stays. Changes made on the other side are made again by themselves where nothing is in their way. The rest are listed with who made them, each with "Apply anyway", and the operator is told. |
| A bad change | A change to where names are forwarded is tried before it is saved. If DNS stops after a change, the UI names the change and undoes it in one click. |
| Upgrade | Replace the binary one node at a time. Mixed versions keep working. |
| Back up and restore | Export configuration as one JSON file. Import it into a fresh node. |
| Lost password | Reset the root password with a command on the node itself. |
| Give someone access | Create a user with the viewer or editor role. |

### Requirements

1. DNS answers never wait for the cluster, the UI or a disk write.
2. A fresh node answers queries only from loopback, private and link-local addresses and from the
   subnets it is directly connected to, so that a misconfigured node is not an open resolver.
3. All nodes in a cluster block and resolve alike once they have synced.
4. Every refusal of a write says why and whether to retry.
5. No change is lost silently. After a split heals, every acknowledged change is in use, or is
   listed for a person to apply or discard.
6. Configuration can be exported and imported.
7. One binary, with no required external services. The UI is embedded.
8. Secrets, query logs and details of the network stay on the nodes. Writing query logs to disk is off
   by default.
9. Nodes can be upgraded one at a time.

### Compute goals

The reference machine is a Raspberry Pi 3: four Cortex-A53 cores, 1 GB of memory, storage on an SD
card. Both `linux/arm64` and 32-bit `linux/arm` builds should work on it.

These are targets, not measurements. Each needs a benchmark before it is treated as met.

| Measure | Target on the reference machine |
| --- | --- |
| Memory | At most 256 MB resident with 2,000,000 blocked names, including the peak during a list update |
| Memory, small setup | Under 64 MB resident with 200,000 blocked names |
| Added latency, local, blocked or cached answer | p99 under 1 ms |
| Added latency, forwarded answer | p99 under 2 ms on top of the upstream's own time |
| Throughput | 2,000 queries per second sustained, with headroom on one core for the rest of the system |
| CPU when idle | Under 1% of one core |
| Start to first answer | Under 5 seconds with 2,000,000 blocked names already compiled |
| List update | Compiling 2,000,000 names does not raise query latency above the targets |
| Disk writes | No writes on the query path. Periodic writes are batched and can be turned off |
| Binary | Under 20 MB stripped |

A proposed split of the 256 MB, to be revised after measurement:

| Part | Budget |
| --- | --- |
| Go runtime, binary and idle state | 20 MB |
| Blocklist index and filter, 2,000,000 names | 24 MB |
| Second blocklist copy during a swap | 24 MB |
| DNS cache | Up to 48 MB. Sized automatically from the memory limit, and configurable |
| SQLite page cache and configuration snapshot | 16 MB |
| Statistics and recent query log | 24 MB |
| Download, parse and compile buffers | 16 MB |
| API, UI and cluster | 16 MB |
| Unallocated | 68 MB |

The process sets a soft memory limit from this budget, and the cache shrinks before anything else
does. The small-setup target depends on that: with 200,000 names the cache sizes itself to about
8 MB and the statistics budget shrinks in proportion.

The budget assumes that the cache and the blocklist are held as a few large arrays of bytes and not
as many small objects. Otherwise the garbage collector's own overhead can exceed the data.

### Delivery in phases

```mermaid
flowchart LR
    mvp["MVP<br/>one node: forward,<br/>cache, zones, blocking"] --> v1["v1<br/>split horizon, users,<br/>statistics, safe mode"]
    v1 --> v2["v2<br/>clustering, serve DoT,<br/>scheduled blocking"]
    v2 --> v3["v3<br/>rolling upgrades,<br/>key rotation"]
    v3 --> v4["v4<br/>serve DoH,<br/>DNSSEC validation"]
```

| Phase | Contents |
| --- | --- |
| MVP | One node. Forwarding to several upstreams over UDP and TCP, cache, custom zones and records, blocklists and allowlist within the memory budget, pausing blocking, API with the cluster envelope, root user, a minimal UI, health endpoint. Storage is already items with a journal, and the clock and transport are already swappable. |
| v1 | Rules by client (split horizon), upstream groups by domain or client, upstream DoT and DoH, users and roles, statistics and query log, Prometheus metrics, export and import, assertions, the check before saving, undo and safe mode, a complete UI. |
| v2 | Clustering: join, election by weight, request routing, sync, blocklist distribution, cluster health. Because splits will happen as soon as clustering exists, v2 also includes handing a split's changes to the primary, the list of changes that were set aside, the handover to a returning node and operator alerts in their first form. The simulation harness gates this release. Apart from clustering, v2 adds serving DoT to clients, blocking on a schedule, and import from Pi-hole. |
| v3 | Rolling upgrade checks, cluster key rotation, cluster-wide statistics. |
| v4 | Serving DoH to clients, local DNSSEC validation, and whatever earlier phases showed to be missing. |

## Alternatives

- **Target a Raspberry Pi 4 or later.** It would remove most memory pressure, but many homes already
  have an older board in a drawer, and a design that fits a Pi 3 fits everything else.
- **Clustering in the MVP.** It would delay a usable single node by months. Shaping storage and the
  API for a cluster from the start gives most of the benefit.

## Open questions

1. Are the latency and throughput targets right? They are proposals and nothing has been measured on a
   Pi 3.
2. Should the 32-bit build be a supported target or best effort? The blocklist hash uses 64-bit
   arithmetic, which is slower there and has not been measured.
3. Should a setup wizard suggest blocklists, or start with none?
4. Does the phase order match what you want to use first? In particular, should safe mode come before
   clustering as proposed?
