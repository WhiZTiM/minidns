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
| Compiling needs more memory than is available | Pressure on DNS | `sys.memory` | Sort in a buffer of fixed size, with a temporary file for the rest, on one goroutine |

### Storage and resources

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| The disk is full | Writes fail | `store.disk_space`, write errors | DNS continues from memory. Statistics and the query log stop first. The primary steps down |
| The SD card is wearing out or failing | Damaged files | Integrity check, read errors | Few writes by design. A standby takes a copy of the database from the primary. A single node restores from an export |
| `cluster.db` is damaged on a standby | Cannot apply changes | `store.integrity` | Take a copy of the database from a neighbour. Keep serving the snapshot in memory meanwhile |
| `cluster.db` is damaged on the primary | Cannot write | `store.integrity` | Step down. Another node takes over and this one takes a copy |
| `cluster.db` is damaged on a single node | Configuration lost | `store.integrity` | Start from the newest automatic backup of `cluster.db` in the data directory, and say how old it is. With no backup, start in safe mode and restore from an export |
| `local.db` is lost | Statistics lost | Startup | Create it again. Configuration is not affected |
| Power is lost during a write | A partial write | Database journal | Transactions. Files are replaced by rename |
| Memory runs out | The process is killed | `sys.memory`, the soft limit | Fixed budgets, the cache shrinks first, `file` mode for blocklists. The service manager restarts the process |
| The process crashes repeatedly | DNS is down on this node | Crash counter at startup | After three failed starts, start in safe mode: forward every query, with no local names and no blocking, and keep the UI up for the repair. Clients that have another DNS server use it |
| The clock is wrong or jumps | Wrong TTLs, TLS failures to upstreams | `sys.clock` | The order of the journal does not use clocks. Certificate dates are not checked between nodes. Durations use the monotonic clock |
| A board with no clock battery starts with only DoT or DoH upstreams | Certificates look invalid, so nothing resolves, so the time is never set | `sys.clock`, `dns.upstream.any` | Not solved. Give such a node one plain upstream, or an address for its time server. See the known gaps |
| A node is restored from an old disk image or VM snapshot | It holds an old configuration, and perhaps changes nobody else has | Its last journal entry is behind the primary's, or has forked from it | If it is behind, it catches up. If it wrote anything after the restore, it hands those changes to the primary like one side of a split. It cannot bring back a deleted item, because nodes never exchange rows |

### Configuration

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| An invalid change | None | Validation before commit | Refused with the reason |
| A valid change that breaks DNS | DNS fails | A check before saving, for upstreams, groups and routing rules. Afterwards, assertions that depend on configuration | The write is refused unless it is sent as unchecked. If DNS fails after a change, the UI names the change and offers to undo it. Nothing is reverted automatically |
| An outage is mistaken for a bad change | The UI names a good change as the likely cause | | Only a changeset that touched the kind of data the failing assertion depends on is named. Nothing is undone unless a person chooses it |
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
| The network splits | A primary on each side, both accepting writes | Seen when they meet | The lower-ranked primary steps down. The nodes of its side hand their changes to the primary that stays, which makes each one again if nothing is in its way. The rest are set aside in a list, and the operator is told. Nothing halts |
| A power cut, and the nodes start before the network between them does | A node that sees nobody could claim and write alone | No member heard since the start | It waits for the settle time before it claims, and answers DNS meanwhile. An admin can end the wait. If it did claim and then meets a primary with a longer history, it gives way whatever its rank |
| A node that gave way after a split becomes primary before its changes were handled | Those changes would wait in a file with nobody to offer them to | A saved file with changesets that are not in the journal | It handles its own saved file before it accepts writes |
| A one-way link | Disagreement about who is reachable | Heartbeats with reachability | A link counts only if messages flow both ways |
| A node flaps | Repeated elections | Election counter | Hold time before taking over. Increasing delays |
| A node returns after a long absence | Stale data | Its last journal entry | It follows the journal or takes a copy, as a standby, before it can become primary |
| A removed node returns | Deleted data could come back | Member list | Refused with `not_member`. It halts, keeps its data readable and offers an export. It must rejoin as new |
| A node is removed while it holds changes that never synced | Those changes are not applied | Shown at removal | The UI warns and asks for confirmation. The removed node keeps its data for export |
| A change from the other side of a split no longer fits, for example it uses a client group that was deleted meanwhile | Could leave no usable configuration | Validation when the primary makes the change again | The change is set aside as invalid. The configuration in use has always passed validation |
| A primary fails before it sent its last change | That change is missing until the node returns | The journals have forked when it returns | The node hands the change to the primary, which makes it again or sets it aside |
| A handover to a returning node fails, or either node restarts during it | The higher-ranked node does not become primary | The freeze timeout, and the node's boot counter | The primary accepts writes again within the freeze timeout at the latest. A freeze is never stored, so a restart ends it. After three attempts the primary stays primary and the operator is told |
| Large imports fill the journal | The database could grow past what can be copied to another node | The size of the changes kept | They are pruned by bytes as well as by count. What that costs is logged as an error and raised as an alert |
| A standby's data is not what the journal says it should be | Wrong configuration on one node | The `before` values and the chain, checked for every entry | It takes a copy of the database |
| A node holds changes that no primary answers for | Those changes are not in use | `cluster.undelivered` | It offers them again at every reconnection, and the operator is told. Its saved file keeps them |
| A restarted node's heartbeats look old | It would be ignored | Boot counter | Heartbeats are ordered by boot counter and sequence |
| Wrong cluster key on one node | It cannot connect | `auth` rejection | Slow retry, and the reason is shown on both sides |
| The cluster key leaks | An attacker could join | | Members are identified by public key, and only listed members are accepted after joining. Change the key |
| A member is compromised | Full access to configuration | | Remove it and change the key. Every member is trusted by design |
| Mixed versions during an upgrade | A node cannot apply some items, or cannot load a copy from a newer node | `cluster.versions`, `cluster.following` | It stores items and passes them on. It cannot become primary until upgraded |
| The stream or a copy is interrupted | Partial data | A `begin` without its `commit`, or a wrong hash | A changeset is applied whole or not at all, and so is a copy. The standby asks again from its last entry |
| Heartbeats loop or are duplicated | Load | Sequence numbers | A heartbeat is passed on only if it is newer than the last one seen from its origin |
| A slow or stalled peer | Queues grow | Queue length | Bounded queues. The link is dropped and reopened |

### API and UI

| Failure | Effect | Detected by | Compensation |
| --- | --- | --- | --- |
| The API is overloaded or attacked | The UI is slow | Rate counters | Rate limits, body size limits. The query path does not share its resources |
| A write is retried after a timeout | A duplicate change | Idempotency key, replicated with the changeset | Applied once, even if the primary changed in between: an offered change whose key is already in the journal is not made again |
| Two people edit the same thing | One edit overwritten | `If-Match` | The second write is refused and the UI shows the newer value |
| The UI is opened on a node that cannot reach the primary | Writes fail | `no_primary` or `node_unreachable` | Reads from `self` still work. The banner explains |
| A password is guessed | Unauthorised access | Failed login counter | Rate limiting, slow hashes, audit log |
| A web page uses DNS rebinding to reach the API from a visitor's browser | Unauthorised requests | `Host` and `Origin` checks | Refused |
| Someone else reaches a fresh node first | They become root | | Setup needs the one-time code from the node's log |

### Known gaps

These have no full answer yet:

1. A single node with a failed disk and no export loses its configuration.
2. Forged answers from an upstream are not detected until local DNSSEC validation exists.
3. A change that breaks DNS and that nobody is watching, such as one made by a script, stays until a
   person undoes it. Only upstreams, groups and routing rules are tried before they are saved.
4. If every node applies a bad change and every node then crashes in a loop, every node forwards
   only, and local names and blocking are off until a person repairs the configuration.
5. A blocklist that blocks something important is found only when a user reports it.
6. Two primaries can each acknowledge a conflicting write. The data is kept and shown, but one user
   will see their change set aside.
7. A board without a clock battery that has only encrypted upstreams cannot set its time.
8. A change to upstreams that is followed by an unrelated outage is still named as the likely cause.
9. A change that a primary acknowledged and had not yet sent is lost if that node's disk is lost
   before it returns.

## Alternatives

- **Stop answering DNS when unhealthy,** so that clients fail over to another server. This is right
  when a healthy second node exists and wrong on a single node. The proposal is to keep answering. See
  the open question in [0007](0007-cluster-health.md).
- **Fail closed on blocklist errors,** blocking everything that cannot be checked. It would turn a disk
  problem into a network outage.

## Open questions

1. Which of the known gaps should be closed before v1?
2. Should the automatic backup of `cluster.db` also be written somewhere other than the data
   directory, as an answer to gap 1? A copy on the same card does not survive the card.
3. Should there be a hardware watchdog integration for boards that have one?
4. Should each row here name its test, so that the table doubles as a test plan?
