# 0007: Cluster health, health checks and safe mode

- Status: Draft
- Author: TBD
- Date: 2027-01-02

## Summary

Each node continuously evaluates a set of **assertions**, small named rules about itself and the
cluster. Their results give the node a health level: healthy, degraded or unhealthy. Health feeds the
UI and an endpoint for external checks.

A configuration change that breaks DNS is handled with four small measures and no automatic revert:
a risky change is tried before it is saved, every change can be undone, the UI names the change
after which DNS stopped working, and a node whose process keeps crashing starts in **safe mode**,
where it only forwards.

Health does not decide which node is primary. That is eligibility, in
[0005](0005-clustering-design.md).

## Motivation

When DNS misbehaves, the whole network appears to be down, including the path to the UI that would be
used to fix it. The system therefore has to notice by itself that something is wrong and say what.
It must make the change that caused it easy to find and to undo, and it must keep the household's
internet working while a person does that.

## Proposal

### Assertions

An assertion is a rule with a name, a severity and a short explanation for the user. Each is checked
on a timer, and again after every configuration change.

| Severity | Meaning |
| --- | --- |
| `critical` | DNS is not being answered correctly |
| `major` | DNS works but part of the product does not |
| `minor` | Something needs attention eventually |

Examples. The last column says whether a configuration change can cause the assertion to fail. The
UI uses it to name the change after which an assertion started to fail.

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
| `sys.safe_mode` | critical | The node is not in safe mode, where it only forwards | No |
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

### Changes that break DNS

Some changes are valid and still break DNS, such as pointing every upstream at an address that does
not answer. A change that would fail validation never gets this far.

minidns is run at home by the person who made the change, who is usually looking at the UI when it
goes wrong. The measures below are chosen for that: they stop the common mistake before it is saved,
and otherwise make the cause obvious and the way back one click. Nothing is reverted automatically.
"Alternatives" says why.

| Measure | What it covers |
| --- | --- |
| A check before saving | A new upstream, group or rule that does not answer |
| Undo | Any change, found afterwards to be wrong |
| Naming the change | DNS stops working soon after a change |
| Containing a failure | A change that the program cannot apply, or a query that it cannot answer |
| Safe mode | A process that crashes again and again at start |

#### A check before saving

A change to how names are forwarded is tried before it is accepted. The primary does this as part of
the write:

| Changed | Tried |
| --- | --- |
| An upstream | A query is sent to it as it would be after the change |
| An upstream group, a routing rule, or `dns.upstream.default` | The group that queries would go to has at least one upstream that answers |

- If the check fails, the write is refused with `check_failed`, and the response says what was tried
  and what came back. Nothing is saved.
- The same request with `unchecked=true` saves it anyway. That is needed: an upstream may be down
  for the moment, or the internet may be down and the change is the repair.
- The check has a short timeout for each upstream, and upstreams are tried at the same time.
- An import is checked once, as a whole.
- It runs on the primary only. A standby on another part of the network may not reach the same
  upstream, and shows that as `dns.upstream.any` on that node.

Other kinds of change are not tried. A record, a filter entry or a client group cannot stop DNS as a
whole.

#### Undo

Every changeset in the journal holds the value of each item before the change, as
[0006](0006-clustering-data.md) defines. A **revert** is a new changeset that writes those values
back.

- It is offered in the message that follows a save, and for any changeset on the audit page whose
  changes the journal still holds.
- It is validated like any write and needs the role that the change itself needed.
- If a later changeset has changed one of the same items, the revert restores only the items that
  nothing has changed since, and lists the rest.
- A change that was written as several changesets, such as an import, is reverted as one, newest
  first.

#### Naming the change

When an assertion marked "from configuration" starts to fail on a node within a minute of that node
applying a changeset, and the changeset changed an item of a kind that the assertion declares, the
node reports the changeset with the failing assertion.

The UI shows it as a banner: "DNS stopped answering on pi-1 after 'Change upstream quad9', a minute
ago", with "Undo". Nothing happens unless a person chooses it. The pairing can be wrong, for example
when the internet fails just after an upstream was edited, and a person can tell.

#### Containing a failure

- **A changeset that cannot be applied to the snapshot** leaves the snapshot as it was. The primary
  tries this before it commits, so there the write is refused. A standby that cannot apply what the
  primary accepted, which should only happen between versions, keeps answering from the snapshot it
  has and fails `dns.snapshot.valid`, naming the changeset. From then on it builds each new snapshot
  from the whole database and not from the one it kept, until one is valid, so that the change it
  could not apply is not left out for good ([0010](0010-dns-engine.md)).
- **A failure while answering one query** ends that query and no other. It is counted and logged.

After these two, a configuration can only stop the process by exhausting memory or by a fault in the
runtime.

#### Safe mode

Safe mode is for a process that keeps dying at start, whatever the cause. Each node counts its own
starts in `local.db`. If the last three all ended without running for a few minutes and without a
clean stop, the next start is in safe mode. The decision counts starts and does not compare times,
because the clock of a board that has just started is often wrong.

In safe mode the node does as little as possible and keeps the internet working:

- **DNS forwards every query.** There are no local names, no blocking and no rules by client. The
  configuration is not loaded into the DNS engine at all.
- **The upstreams** are those of the default upstream group, if the configuration can be read. If it
  cannot, they are the resolvers that the operating system has, leaving out this node's own
  addresses.
- **The API and the UI work as usual,** with the usual roles, so that the configuration can be
  repaired. Every page shows that the node is in safe mode and why.
- **`sys.safe_mode` fails,** so the node is unhealthy, `/healthz` fails and a virtual IP moves to
  another node.
- **In a cluster the node keeps following the journal,** so its data stays in step. It is not
  eligible to be primary while another member is.

The node leaves safe mode when an admin chooses "Start normally", or when the process is restarted
after something was changed. If it dies again in the same way, it is in safe mode again at the next
start.

What household members see in safe mode is the internet without ad blocking, and local names that do
not resolve. That is much less than what they see when DNS is down.

A single node whose `cluster.db` is damaged starts from its newest automatic backup
([0006](0006-clustering-data.md)) and says how old it is. With no backup it starts in safe mode.

## Alternatives

- **Health from heartbeats only.** A node can exchange heartbeats perfectly while its DNS socket is
  closed.
- **Health decides who is primary.** See [0005](0005-clustering-design.md). It leaves no primary
  during an internet outage, and a primary that is unhealthy could not accept the change that
  would make it healthy again.
- **Automatic revert.** An earlier draft put every changeset on probation for 60 seconds. If an
  assertion then started to fail on the primary, the primary reverted everything on probation, and
  the cluster entered a mode in which only root could write. It protects a change that nobody is
  watching, which is rare at home. Its judgement can be wrong: an internet outage just after an
  upstream was edited reverts a good change and locks the cluster. It also needed rules for blame,
  for several changes on probation together and for applying the innocent ones again.
- **A standby that quarantines itself.** In the same draft, a standby that a change broke answered
  from an older configuration while the cluster used the new one. All nodes run the same
  configuration, so a change that breaks one node alone is unusual, and a node that must differ has
  node overrides. The cost was two nodes of one cluster answering differently, and a further
  condition on who may be primary.
- **Starting from the last known good configuration** after repeated crashes, worked out from the
  journal. It keeps local names and blocking, but helps only when a recent change is the cause, and
  each node must keep a mark that can go stale. Forwarding needs no history and also covers a
  damaged database.
- **Confirming every risky change**, as some routers do: revert unless the user clicks "keep" within
  a minute. Reliable, and tedious. The check before saving catches the same mistakes without a
  second click.

## Open questions

1. Which other changes deserve a check before saving? A blocklist that would block a name that
   the household depends on is a candidate.
2. Should an unhealthy node stop answering DNS, so that clients fail over to another server, or keep
   answering as well as it can? The proposal is to keep answering.
3. Should `/healthz` return a failure for `degraded` 2, so that a virtual IP moves away sooner?
4. What should `sys.clock` do on a single node, where there is nothing to compare with?
5. Should a node in safe mode have upstreams of its own in `config.yaml`, for when the configuration
   cannot be read and the operating system's resolver is the node itself?
6. Is three failed starts the right number, and should the node also try a normal start again by
   itself after some hours?
