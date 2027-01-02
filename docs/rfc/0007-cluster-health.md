# 0007: Cluster health, health checks and safe mode

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

Each node continuously evaluates a set of **assertions**, small named rules about itself and the
cluster. Their results give the node a health level: healthy, degraded or unhealthy. Health feeds the
UI and an endpoint for external checks. **Safe mode** uses some of the same assertions to revert a
configuration change that breaks DNS.

Health does not decide which node is primary. That is eligibility, in
[0005](0005-clustering-design.md).

## Motivation

When DNS misbehaves, the whole network appears to be down, including the path to the UI that would be
used to fix it. The system therefore has to notice by itself that something is wrong, say what, and
undo a change that caused it.

## Proposal

### Assertions

An assertion is a rule with a name, a severity and a short explanation for the user. Each is checked
on a timer, and again after every configuration change.

| Severity | Meaning |
| --- | --- |
| `critical` | DNS is not being answered correctly |
| `major` | DNS works but part of the product does not |
| `minor` | Something needs attention eventually |

Examples. The last column says whether a configuration change can cause the assertion to fail, which
matters for safe mode.

| Assertion | Severity | Rule | From configuration |
| --- | --- | --- | --- |
| `dns.listening` | critical | Every configured DNS socket is open | No |
| `dns.self_query` | critical | A query to the node's own listener is answered in time | Yes |
| `dns.upstream.any` | critical | Every upstream group in use has at least one working upstream | Yes |
| `dns.snapshot.valid` | critical | The current configuration built into a snapshot | Yes |
| `store.integrity` | critical | The configuration database opens and passes its check | No |
| `blocklist.loaded` | major | Every enabled list has a compiled copy | No |
| `blocklist.read` | major | Reads of the compiled blocklist succeed | No |
| `blocklist.fresh` | minor | No list is older than its refresh interval several times over | No |
| `dns.upstream.all` | minor | Every upstream is working | No |
| `dns.clients.refused` | minor | No local-looking client is being refused | Yes |
| `store.disk_space` | major | Free space is above a threshold | No |
| `sys.memory` | major | Memory in use is below the configured limit | Yes |
| `cluster.primary_known` | major | The node knows a primary | No |
| `cluster.eligible` | major | At least one node is eligible to be primary | No |
| `cluster.converged` | minor | The node's last journal entry is the primary's | No |
| `cluster.following` | major | This node can apply the primary's journal, or load a copy of its database | No |
| `cluster.set_aside` | major | No change that was set aside after a split awaits a decision | No |
| `cluster.undelivered` | major | This node holds no changes that a primary has still to answer for | No |
| `cluster.handover` | minor | No handover to a higher-ranked node was given up | No |
| `cluster.quarantined` | major | This node is serving from its last known good configuration, or would be and cannot | No |
| `cluster.members` | major | At most eight members, and no member unreachable for long | No |
| `cluster.versions` | minor | All members can apply all item types and schemas in use | No |
| `sys.clock` | minor | The clock is plausible, checked against other members | No |

Assertions are declared in code in one registry. Thresholds are dynamic settings and can be
overridden for one node. An assertion must be cheap and must not block the query path. Apart
from those that are about upstreams, it must not depend on the internet: `dns.self_query` asks for a
name that is answered locally.

Each assertion marked "from configuration" also declares which kinds of item can cause it to fail.
`dns.upstream.any` names upstreams, upstream groups and routing rules. `sys.memory` names settings
and list subscriptions.

To avoid flapping, an assertion changes state only after several consecutive results.

Assertions are checks of the running system. They are different from the validation of a change
before it is committed, which looks only at the data.

Each operator alert in [0006](0006-clustering-data.md) has an assertion here: `cluster.set_aside`,
`cluster.undelivered`, `cluster.following` and `cluster.handover`. Until alerts have an RFC of their own
and a way to reach a person, raising the assertion is how an alert shows.

### Health levels

| Level | Rule | Effect |
| --- | --- | --- |
| `healthy` | Every assertion passes | None |
| `degraded` 1 | Only minor assertions fail | Shown in the UI |
| `degraded` 2 | A major assertion fails | Shown prominently |
| `unhealthy` | A critical assertion fails | Shown as a failure. `/healthz` fails, so a virtual IP moves away |

```mermaid
flowchart LR
    a["Assertions, checked on a timer<br/>and after every change"] --> c{"Any critical<br/>failing?"}
    c -- "yes" --> u["unhealthy"]
    c -- "no" --> m{"Any major<br/>failing?"}
    m -- "yes" --> d2["degraded 2"]
    m -- "no" --> n{"Any minor<br/>failing?"}
    n -- "yes" --> d1["degraded 1"]
    n -- "no" --> h["healthy"]
    u --> hb["Heartbeat to all nodes,<br/>UI, /healthz"]
    d2 --> hb
    d1 --> hb
    h --> hb
```

The level is the worst of the failing assertions. A node reports its level and the names of failing
assertions in every heartbeat, so each node can show the health of all of them.

An unhealthy node can still be primary if it is eligible. Being unable to reach any upstream says
nothing about whether the node can safely store a change, and it is often the reason a change is
needed.

Cluster health is derived in the same way: `healthy` when every member is healthy and converged,
`degraded` when any member is degraded or unreachable, and `unhealthy` when no primary exists or any
member is unhealthy.

### Health endpoints

| Endpoint | Purpose | Authentication |
| --- | --- | --- |
| `GET /healthz` | For keepalived, Docker and monitors. Returns 200 unless the node is unhealthy, with the level in the body | None |
| `GET /metrics` | For Prometheus, in its text format. Holds no queried names and no client addresses | None |
| `GET /api/v1/health` | Level and every assertion with its last result and explanation | Viewer |
| `GET /api/v1/cluster/health` | The same for all members, from heartbeats | Viewer |

`/healthz` and `/metrics` always answer for the node that received them and are never routed.
`/healthz` reveals only the level. Prometheus reads each node of a cluster separately.

### Safe mode

Safe mode protects against a configuration change that is valid but breaks DNS, such as pointing
every upstream at an address that does not answer. A change that would fail validation never gets
this far.

**Probation.** Every changeset is on probation for a short period after the primary applies it, 60
seconds by default. A changeset becomes **good** when its probation ends without it being blamed,
whether or not later changesets have arrived meanwhile. The journal in
[0006](0006-clustering-data.md) holds the previous value of every item that a changeset changed, and
it is replicated, so any node that becomes primary can revert those still on probation.

**Blame.** A changeset is blamed on a node only when all of these hold:

- an assertion marked "from configuration" starts to fail
- that assertion was passing on the node immediately before it applied the change
- the changeset changed an item of a kind that the assertion declares
- the node applied the change as it happened, and not while catching up after an absence

An internet outage that follows an edit to a record therefore blames nothing. One that follows an
edit to an upstream can still be blamed wrongly, so the revert is always visible and easy to undo, as
described below.

**When the primary is the one that fails.** The primary reverts by itself:

1. It writes one **revert**: a changeset that restores the previous values of every item changed by
   the changesets still on probation. It is validated like any write.
2. The revert reaches the standbys like any other changeset, so the cluster converges on data that
   works.
3. The cluster enters safe mode. The safe mode state is a replicated item, so it survives a change
   of primary.

All nodes run the same configuration. A change that is broken everywhere therefore breaks the
primary too, and this rule catches it.

```mermaid
sequenceDiagram
    participant U as Admin
    participant P as Primary
    participant S as Standby
    U->>P: change, changeset 42
    P->>P: validate, commit, swap snapshot, start probation
    P->>S: sync changeset 42
    S->>S: swap snapshot
    Note over P: dns.upstream.any starts failing on the primary
    P->>P: write changeset 43, which restores the old values
    P->>S: sync changeset 43
    P->>P: swap snapshot, assertions pass
    S->>S: swap snapshot
    Note over P,S: safe mode, only root may write
    U->>P: root reviews, edits and tries again, or leaves safe mode
```

**When only a standby fails.** A change that breaks one standby and not the primary is specific to
that node. Reverting it for the whole cluster would be wrong, so the standby **quarantines** itself:

1. It rebuilds its snapshot from its own last known good configuration and serves from that. DNS
   recovers at once on this node.
2. It keeps following the journal, so its data stays in step with the cluster. Only the snapshot it
   serves from is older.
3. It raises `cluster.quarantined`, naming the changeset, and reports it in its heartbeat. Every
   node's UI shows a banner that offers root two actions: revert the changeset for the cluster, or
   fix the node, for example with a node override. If later changesets have changed the same
   items, the revert restores only the items that nothing has changed since, lists the rest, and
   is validated like any write.
4. It leaves quarantine when a later configuration passes on it.

A quarantined node is not eligible to be primary. The one exception is when no other node is
eligible: it may then take over. It reverts nothing by itself, because the changeset it quarantined
may be old and have later work built on it. It enters safe mode, keeps serving from its last known
good configuration, and leaves the decision to root.

**Last known good.** Each node remembers, in `local.db`, the newest journal entry under which its own
assertions passed for a probation period. It keeps no copy of that configuration. When it needs it,
for quarantine or at startup, it works it out in memory: the items as they are, with the `before`
values of every later journal entry put back, newest first. `cluster.db` is not changed, so the node
keeps following the journal.

The mark is local and is not synced. If the entry it names is no longer in the node's journal, or
the changes after it were removed, the node has nothing to go back to. That can happen after it took
a copy of the database, or after more than the kept number of changesets. The node then keeps the
configuration it has, reports `cluster.quarantined` as failing with that reason, and leaves the rest
to root and to the other nodes.

**In safe mode:**

- Only root can write.
- The UI shows which changesets were reverted, which assertion failed and on which node. Changesets
  that were reverted only because they shared the probation period with the blamed one are listed,
  each with an offer to apply it again.
- Root leaves safe mode explicitly, or by applying a new change that passes probation.

**Startup.** If the process has exited abnormally several times within a few minutes, it starts from
the last known good configuration, quarantined. This covers a change that crashes the process before
probation can act.

**Limits.**

- A revert is never reverted automatically. If the cluster is still failing afterwards, it stays in
  safe mode and waits for a person.
- A revert never touches users, tokens, session signing keys, cluster members or weights. Restoring
  one of those would give back access that someone had deliberately removed, or change who is
  primary. Changes to them are not subject to probation.
- If a split is in progress, the revert is an ordinary changeset, and is handled like one when the
  split heals.
- Blocklist updates are not changesets. A list that fails to compile is simply not swapped in.

## Alternatives

- **Health from heartbeats only.** A node can exchange heartbeats perfectly while its DNS socket is
  closed.
- **Health decides who is primary.** See [0005](0005-clustering-design.md). It leaves no primary
  during an internet outage, and a primary that is unhealthy could not write the revert that would
  make it healthy again.
- **Any failing node reverts the change for the cluster.** A standby with a local fault, such as
  another program on port 53, would undo a good change for everyone.
- **One changeset on probation at a time**, refusing other writes meanwhile. Reverts are then exact,
  but the second of two quick edits is refused for a minute.
- **Revert to each node's own last known good.** Nodes would revert to different points. The
  replicated journal gives the cluster one definition of what is reverted.
- **Require confirmation of every change**, as some routers do: revert unless the user clicks "keep"
  within a minute. Reliable, but tedious for routine edits. It could be offered for risky settings.

## Open questions

1. Is 60 seconds the right probation period? Some failures, such as memory growth, appear later.
2. Should an unhealthy node stop answering DNS, so that clients fail over to another server, or keep
   answering as well as it can? The proposal is to keep answering.
3. Should `/healthz` return a failure for `degraded` 2, so that a virtual IP moves away sooner?
4. What should `sys.clock` do on a single node, where there is nothing to compare with?
5. Should an upstream outage be told apart from a bad upstream setting before blaming a changeset
   that changed upstreams, for example by checking whether the upstreams from before the change
   still answer?
