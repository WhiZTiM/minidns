# 0016: Failure mode analysis and compensating mechanisms

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

This RFC lists the ways minidns can fail, what each failure does to users, how it is detected and what
compensates for it. It collects in one place the protections that other RFCs define, so that gaps are
visible. The guiding rule is that DNS keeps answering from the last valid state, and everything else
may degrade.

## Motivation

When this service fails, the network appears to be down and the person who could fix it may not be
able to reach the UI. Each failure therefore needs an answer decided in advance, and each answer needs
a test.

## Proposal

### Principles

1. **Serve from the last valid state.** A failed update of any kind leaves the previous snapshot,
   list or configuration in use.
2. **Degrade features before DNS.** Statistics, the query log, the UI and writes are all given up
   before an answer is.
3. **Bound everything.** Memory, disk, queues, message sizes and time spent on any input.
4. **Prefer refusing to guessing.** A write that cannot be made safely is refused with a reason.
5. **Heal without help where no change would be lost.** Otherwise stop and ask.
6. **Say what is wrong.** Every degraded state corresponds to an assertion in
   [0007](0007-cluster-health.md).

```mermaid
flowchart LR
    subgraph first["Given up first"]
        a["Query log to disk"] --> b["Statistics"]
    end
    subgraph then["Then"]
        c["Writes and list updates"] --> d["API and UI"]
    end
    subgraph last["Kept as long as the process runs"]
        e["Forwarding and cache"] --> f["Blocking, custom records<br/>from the last valid snapshot"]
    end
    first --> then --> last
```

### DNS path

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| One upstream is down or slow | Slower answers for a moment | Timeouts, upstream health | Fail over within the group, mark it down, retry with increasing delays |
| Every upstream in a group is down | Names not in the cache fail | `dns.upstream.any` | Serve expired cache entries. Custom records and blocking still work |
| The internet link is down | As above | As above | As above. Local names keep working, which is when they matter most |
| An upstream returns wrong or forged answers | Wrong answers | Not detected without DNSSEC validation | Encrypted transport to upstreams. Local validation is planned |
| A malformed or hostile query | None | Parser | Size limits, no panics, fuzzing. A recovered panic in a handler answers with a failure and is counted |
| A flood of queries | Latency, memory | Rate counters | Limits per client, bounded in-flight table, queries from outside the allowed networks refused |
| The node is used as an open resolver | Abuse | | Only local networks are answered by default |
| The cache is full | More upstream queries | | Eviction of the least recently used entries, fixed budget |
| A blocklist bucket cannot be read from disk, or fails its checksum | A blocked name may be answered | Read error, `blocklist.read` | Treat as not blocked, count it, alert. Fall back to rebuilding from the stored lists |
| A hash collision blocks a name that is on no list | One site unreachable | A user report | The lookup page shows which lists matched. Allowing the name overrides it. About 1 in 2 trillion |
| Port 53 is already in use | No DNS on this node | `dns.listening` | Clear error at start. The node reports unhealthy, and `/healthz` fails so that a virtual IP moves away. It can still be primary, since storing configuration does not need port 53 |
| A local client is refused because its address is outside the allowed networks | No DNS for that client | `dns.clients.refused` | Connected subnets are allowed by default. The assertion names the address |
| A client's real address is hidden by a router or tunnel | Rules by client apply to the wrong device | The lookup page shows the address minidns sees | None automatic |

### Blocklists

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| A list's host is unreachable | The list becomes old | `blocklist.fresh` | Keep the last good copy, retry with increasing delays |
| A list is huge or expands enormously when decompressed | Memory or disk exhaustion | Size limits while streaming | Stop the download, keep the previous copy, report |
| A list suddenly becomes empty or tiny | Blocking stops for its names | Comparison with the previous copy | Refuse a list that shrank by more than a set share, unless a user confirms |
| A list contains a name that breaks the network, such as a major domain | Sites unreachable | A user report | Allowlist, lookup page, disabling the list |
| The process stops during a compile | Temporary files left behind | Startup | Compile into new files and swap by rename. Clean up at start |
| The compiled file is damaged | Wrong lookups | Checksums on every section, checked on open, and on every bucket, checked on read | Rebuild from the stored lists |
| Compiling needs more memory than is available | Pressure on DNS | `sys.memory` | Compile partition by partition, with a limit on the size of a partition, on one goroutine that yields to queries |

### Storage and resources

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| The disk is full | Writes fail | `store.disk_space`, write errors | DNS continues from memory. Statistics and the query log stop first. The primary steps down |
| The SD card is wearing out or failing | Damaged files | Integrity check, read errors | Few writes by design. A standby syncs again from the primary. A single node restores from an export |
| `config.db` is damaged on a standby | Cannot apply changes | `store.integrity` | Discard and sync again. Keep serving the snapshot in memory meanwhile |
| `config.db` is damaged on the primary | Cannot write | `store.integrity` | Step down. Another node takes over and this one syncs again |
| `config.db` is damaged on a single node | Configuration lost | `store.integrity` | Start from the last known good copy in `local.db` if present, in safe mode. Otherwise restore from an export |
| `local.db` is lost | Statistics lost | Startup | Create it again. Configuration is not affected |
| Power is lost during a write | A partial write | Database journal | Transactions. Files are replaced by rename |
| Memory runs out | The process is killed | `sys.memory`, the soft limit | Fixed budgets, the cache shrinks first, `file` mode for blocklists. The service manager restarts the process |
| The process crashes repeatedly | DNS is down on this node | Crash counter at startup | Start from last known good in safe mode. Clients use the other DNS server |
| The clock is wrong or jumps | Wrong TTLs, TLS failures to upstreams | `sys.clock` | Versions do not use clocks. Certificate dates are not checked between nodes. Durations use the monotonic clock |
| A board with no clock battery starts with only DoT or DoH upstreams | Certificates look invalid, so nothing resolves, so the time is never set | `sys.clock`, `dns.upstream.any` | Not solved. Give such a node one plain upstream, or an address for its time server. See the known gaps |
| A node is restored from an old disk image or VM snapshot | It could reissue old version numbers, and bring back deleted items | Sync shows that others are ahead of it, or that it is behind a removal point | It discards its database, takes a new incarnation and syncs from the beginning |

### Configuration

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| An invalid change | None | Validation before commit | Refused with the reason |
| A valid change that breaks DNS | DNS fails | Assertions that depend on configuration, during probation | If the primary fails: it reverts everything still on probation and the cluster enters safe mode. If only a standby fails: that node serves from its last known good and asks root |
| An outage is mistaken for a bad change | A good change is reverted | | Only a changeset that touched the kind of data the failing assertion depends on is blamed. The revert is listed and can be applied again |
| A change that locks the administrator out | No access to the UI | | Listen addresses are static and cannot be changed remotely. Root reset from the shell |
| A wrong node override | One node misbehaves | That node's assertions | As for any change. Removing the override is an ordinary write through the primary |
| An accidental mass deletion | Data lost | | Changeset history and revert. Export for backup |

### Cluster

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| A standby fails | None for DNS, if clients have another server | Heartbeats | It syncs when it returns |
| The primary fails | Writes refused for about ten seconds | Heartbeats | The standbys still hear each other. The highest-ranked eligible one takes over |
| A link fails but another path exists | None | Link state | Heartbeats are passed on and requests are relayed through other nodes |
| Every upstream is down, or the internet link is | DNS degrades as in the first table | `dns.upstream.any` | The cluster keeps its primary and accepts writes. Eligibility does not depend on upstreams |
| No node is eligible | No writes | `cluster.eligible` | Shown on every node. Repair or upgrade one node |
| The network splits | A primary on each side, both accepting writes | Seen when they meet | The lower-ranked primary steps down. The other collects its writes before accepting more. Sets merge automatically with a merge report. A user chooses the authoritative side for the rest, and writes to conflicting data halt until then |
| A one-way link | Disagreement about who is reachable | Heartbeats with reachability | A link counts only if messages flow both ways |
| A node flaps | Repeated elections | Election counter | Hold time before taking over. Increasing delays |
| A node returns after a long absence | Stale data | Packet hash | It syncs as a standby before it can become primary |
| A removed node returns | Deleted data could come back | Member list | Refused with `not_member`. It halts, keeps its data readable and offers an export. It must rejoin as new |
| A node is removed while it holds changes that never synced | Those changes are not merged | Shown at removal | The UI warns and asks for confirmation. The removed node keeps its data for export |
| A merged configuration is invalid although no single item conflicts | Could leave no usable configuration | Validation during merge | Fixed repair rules in [0006](0006-clustering-data.md). Failing those, the node keeps its last valid snapshot and stays eligible |
| A restarted node's heartbeats look old | It would be ignored | Boot counter | Heartbeats are ordered by incarnation, boot counter and sequence |
| Wrong cluster key on one node | It cannot connect | `auth` rejection | Slow retry, and the reason is shown on both sides |
| The cluster key leaks | An attacker could join | | Members are identified by public key, and only listed members are accepted after joining. Change the key |
| A member is compromised | Full access to configuration | | Remove it and change the key. Every member is trusted by design |
| Mixed versions during an upgrade | A node cannot apply some packets | `cluster.versions` | It stores and passes them on. It cannot become primary until upgraded |
| A sync is interrupted | Partial data | Packet hash | A sync round is stored whole or not at all. The sync resumes |
| More than eight members after a merge | | `cluster.members` | Existing nodes keep working. Membership changes halt until a user removes nodes |
| Heartbeats loop or are duplicated | Load | Sequence numbers | A heartbeat is passed on only if it is newer than the last one seen from its origin |
| A slow or stalled peer | Queues grow | Queue length | Bounded queues. The link is dropped and reopened |

### API and UI

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| The API is overloaded or attacked | The UI is slow | Rate counters | Rate limits, body size limits. The query path does not share its resources |
| A write is retried after a timeout | A duplicate change | Idempotency key, replicated with the changeset | Applied once, even if the primary changed in between |
| Two people edit the same thing | One edit overwritten | `If-Match` | The second write is refused and the UI shows the newer value |
| The UI is opened on a node that cannot reach the primary | Writes fail | `no_primary` or `node_unreachable` | Reads from `self` still work. The banner explains |
| A password is guessed | Unauthorised access | Failed login counter | Rate limiting, slow hashes, audit log |
| A web page uses DNS rebinding to reach the API from a visitor's browser | Unauthorised requests | `Host` and `Origin` checks | Refused |
| Someone else reaches a fresh node first | They become root | | Setup needs the one-time code from the node's log |

### Known gaps

These have no full answer yet:

1. A single node with a failed disk and no export loses its configuration.
2. Forged answers from an upstream are not detected until local DNSSEC validation exists.
3. A change that breaks DNS only for some clients, or only after the probation period, is not caught
   by safe mode.
4. If every node applies a bad change and every node then crashes in a loop, recovery depends on each
   node's own last known good copy.
5. A blocklist that blocks something important is found only when a user reports it.
6. Two primaries can each acknowledge a conflicting write. The data is kept and shown, but one user
   will see their change set aside.
7. A board without a clock battery that has only encrypted upstreams cannot set its time.
8. A change to upstreams that is followed by an unrelated outage can still be reverted wrongly.

## Alternatives

- **Stop answering DNS when unhealthy,** so that clients fail over to another server. This is right
  when a healthy second node exists and wrong on a single node. The proposal is to keep answering. See
  the open question in [0007](0007-cluster-health.md).
- **Fail closed on blocklist errors,** blocking everything that cannot be checked. It would turn a disk
  problem into a network outage.

## Open questions

1. Which of the known gaps should be closed before v1?
2. Should minidns write a periodic automatic export to its data directory, as a cheap answer to gap 1?
3. Should there be a hardware watchdog integration for boards that have one?
4. Should each row here name its test, so that the table doubles as a test plan?
