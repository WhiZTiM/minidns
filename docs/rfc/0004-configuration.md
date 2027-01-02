# 0004: Configuration and configuration management

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

Very little is configured statically: only what a node needs before it can open its database and
sockets. Everything else is dynamic, stored in SQLite, changed through the API and synced across the
cluster. A dynamic setting has a cluster-wide value and may have an override for one node. Both are
synced, so an administrator can set a value for any node from the primary.

## Motivation

Static files drift apart between nodes and need a shell to change. Dynamic configuration that exists
only on one node cannot be managed from the cluster. Settings such as buffer sizes legitimately differ
between a Pi and a larger machine, so per-node values are needed, but they should be managed in the
same way as everything else.

## Proposal

### What is stored

| Data | Storage | Synced |
| --- | --- | --- |
| Static settings: listen addresses, data directory, cluster key | `config.yaml` | No |
| Node identity: private key and certificate | Local files, created on first start | No |
| DNS data: zones, records, routing rules, client groups, upstreams, list subscriptions, allowed and blocked names | Items in `cluster.db` | Yes |
| Settings and node overrides | Items in `cluster.db` | Yes |
| Users, tokens, session signing keys | Items in `cluster.db` | Yes |
| Cluster members and weights | Items in `cluster.db` | Yes |
| Downloaded and compiled blocklists | Files | Content is distributed, see [0006](0006-clustering-data.md) |
| Statistics | Memory, written periodically to `local.db` | No |
| Query log | Recent entries in memory, optional size-capped files | No |
| DNS cache | Memory only | No |
| Which journal entry was last known to work on this node | `local.db` | No |

```mermaid
flowchart TB
    subgraph nodeA["Node pi-1"]
        direction TB
        ya["config.yaml and node key<br/>static, written by the admin"]
        ca[("cluster.db<br/>DNS data, settings, overrides,<br/>users, members")]
        fa["lists/<br/>normalised and compiled blocklists"]
        la[("local.db<br/>statistics, node state")]
        ma["Memory only<br/>DNS cache, recent query log"]
    end
    subgraph nodeB["Node pi-2"]
        direction TB
        yb["config.yaml and node key"]
        cb[("cluster.db")]
        fb["lists/"]
        lb[("local.db")]
        mb["Memory only"]
    end
    ca == "journal entries" ==> cb
    fa == "list content, by hash" ==> fb
```

Only the two thick arrows cross between nodes. Everything else belongs to one node.

### Static configuration

`config.yaml` is what the process starts from. It is written by the administrator and never changed by
the process.

```yaml
data_dir: /var/lib/minidns
dns:
  listen: ["0.0.0.0:53", "[::]:53"]
http:
  listen: "0.0.0.0:8080"
cluster:
  listen: ":6813"
  key: "<generated key>"
```

A setting is static only if at least one of these is true:

- it is needed before the database can be opened, such as the data directory
- changing it remotely could cut off the node, such as listen addresses
- it is a secret that must never be synced, such as the cluster key

Every static setting has a default, so a single node starts with no file at all. Flags and environment
variables can set the same values.

`config.yaml`, the node's private key and `cluster.db` all hold secrets, so only the service user can
read them.

### Dynamic settings

A setting has a dotted key, a type and a value. Examples:

| Key | Type | Meaning |
| --- | --- | --- |
| `sys.download.buffer_size` | size | Buffer used when streaming a list to disk |
| `sys.memory.limit` | size | Soft memory limit for the process |
| `dns.cache.size` | size or `auto` | Memory given to the DNS cache |
| `dns.upstream.default` | key | The upstream group used when no routing rule matches |
| `dns.blocklist.storage` | enum | `auto`, `memory` or `file` |
| `dns.block.response` | enum | How a blocked name is answered |
| `cluster.heartbeat.interval` | duration | Time between heartbeats |
| `querylog.disk.enabled` | bool | Whether the query log is written to disk |

Every key is declared in code in one registry, with:

- its type, default and bounds
- its scope: `cluster` only, or `node` if an override is allowed
- whether a change applies at once or needs a restart
- the role needed to change it

Sizes and durations are written with units, such as `8MB` and `30s`.

### Profiles

A **profile** is a named set of defaults for the keys that decide how much memory a node uses. It is
chosen when minidns is installed, and can be changed later.

`sys.profile` is a setting like any other, with the scope `node`: a cluster may have a small board
and a larger machine, each with its own.

| Key | `standard` | `low_memory` |
| --- | --- | --- |
| `dns.blocklist.storage` | `auto` | `file` |
| `dns.cache.size` | `auto` | `2MB` |
| `sys.memory.limit` | none | `64MB` |
| `querylog.memory.entries` | 10,000 | 1,000 |
| `stats.top.size` | 25 | 10 |

The figures are proposals and have not been measured on a small board.

- **A profile only changes defaults.** A value set for the cluster or for the node still wins, so the
  order in the next section gains one step and loses none.
- **It is made of limits that exist.** Blocklists, the DNS cache, the query log and statistics are
  what use memory, and each already has a key.
- **The configuration itself stays in memory in every profile.** Zones, records, groups and rules of
  a large home are a few megabytes. Answering them from the database is left for later, behind the
  interfaces that [0010](0010-dns-engine.md) describes.

### Cluster values and node overrides

The effective value of a key on a node is the first of these that exists:

1. the override for that node
2. the cluster-wide value
3. the default of the node's profile, for the few keys that a profile sets
4. the default declared in code

For example, with `sys.download.buffer_size` set to `8MB` for the cluster and to `1MB` for node
`pi-2`, `pi-2` uses 1 MB and every other node uses 8 MB.

```mermaid
flowchart LR
    subgraph synced["Synced to every node"]
        o["Override items<br/>pi-2: 1MB"]
        c["Cluster value item<br/>8MB"]
    end
    d["Default in code<br/>4MB"]

    subgraph pi1["Node pi-1"]
        r1{"Override<br/>for pi-1?"} -- "no" --> r1c{"Cluster<br/>value?"} -- "yes" --> e1["8MB"]
    end
    subgraph pi2["Node pi-2"]
        r2{"Override<br/>for pi-2?"} -- "yes" --> e2["1MB"]
    end

    o --> r1
    o --> r2
    c --> r1c
    d -. "used only if neither exists" .-> r1c
```

- Both are items and both are synced to every node. A cluster value is a `setting` item whose ID
  is the key. An override is a `setting_override` item whose ID is the node and the key.
- Because overrides are synced, an administrator sets one through the primary like any other write.
  There is no need to connect to the node concerned, and the node picks up its override even if it was
  offline when the change was made.
- Each node reads only its own overrides when it builds a snapshot, and ignores the others.
- Keys whose scope is `cluster` reject overrides. This covers values that must agree for the cluster to
  work, such as heartbeat timing.
- Defaults are never stored, so that a new release can improve a default.
- Removing a node also removes its overrides.
- An override is stored under the node's ID. The API and UI accept and show the node's name.

The API returns the effective value together with where it came from:

```json
{
  "key": "sys.download.buffer_size",
  "default": "4MB",
  "cluster": "8MB",
  "overrides": { "pi-2": "1MB" },
  "effective": { "pi-1": "8MB", "pi-2": "1MB" }
}
```

### Applying a change

```mermaid
sequenceDiagram
    participant U as Admin
    participant S as Standby pi-2
    participant P as Primary pi-1
    U->>S: PUT /api/v1/config/{key}/nodes/pi-2
    S->>P: route to the primary
    P->>P: validate, commit the changeset
    P-->>S: response, via pi-2
    S-->>U: 200
    P->>S: stream the changeset
    P->>P: build snapshot, swap
    S->>S: build snapshot with its own override, swap
```

1. The primary validates the value against the registry, and the whole resulting configuration for
   consistency. The assertions in [0007](0007-cluster-health.md) are a different thing: they check
   the running system afterwards.
2. It commits the items and their journal entry in one transaction, and streams the entry to the
   standbys.
3. Each node builds a new snapshot and swaps it in. A node that cannot apply the change keeps its last
   valid snapshot and reports the failure.

A node stores keys it does not know and passes them on, so that nodes can be upgraded one at a time.

### Why SQLite

The first draft proposed `bbolt`. This revision proposes SQLite through `modernc.org/sqlite`, which
needs no cgo.

- The UI needs to list, filter, sort and page through zones, records and names. With a key-value store
  each of those is code we write and test.
- DNS data has relations: records belong to zones and rules refer to client groups. Constraints catch
  mistakes that would otherwise need hand-written checks.
- Statistics and query-log history, if kept, are queried by time and by field.
- Schema changes have a well-known migration path.

The costs, from the [earlier measurements](../agent-research/2026-12-26-001-dns-library-and-storage.md):
4.26 MB more binary and seven modules, against 0.26 MB and one module for `bbolt`. Memory use in the
prototype was similar. The query path never touches the database, so its speed affects only the API
and startup.

## Alternatives

- **`bbolt`.** Smaller and simpler. It remains the fallback if SQLite's size or its behaviour on a
  32-bit Pi proves a problem.
- **Everything in a file.** Familiar, but it cannot be replicated change by change and invites editing
  by hand on one node.
- **Node settings only in the node's own file.** This is what the first draft did. It needs a shell on
  each node to change a buffer size.
- **Overrides stored only on the node concerned.** They could not be set while the node is offline, and
  a replaced node would lose them.
- **Labels or node groups** instead of per-node overrides. More general, but with at most eight nodes
  it adds a concept without removing work.

## Open questions

1. Is YAML worth a dependency for a handful of static keys? Flags, environment variables and a
   `key = value` file would need only the standard library.
2. Should the cluster key be accepted from a separate file, so that `config.yaml` can be shared or kept
   in version control?
3. Which settings need a restart? The aim is none, but listen addresses are static for that reason.
4. Should an override be allowed to outlive its node, for a node that is being replaced under the same
   name?
5. `modernc.org/sqlite` on 32-bit ARM has not been tried.
