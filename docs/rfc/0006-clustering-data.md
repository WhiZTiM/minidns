# 0006: Clustering data

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

This RFC lists the datasets that are replicated across a cluster and describes how they are versioned,
synced and merged. The unit of replication is the **packet**: one small, versioned value that is
always replaced whole. Large content, mainly blocklists, travels separately as compressed files
identified by their hash.

After a split, set-like datasets merge automatically and every value that the merge sets aside is
recorded in a merge report. For the rest, both values are kept and a user chooses which side is
authoritative.

## Motivation

[0005](0005-clustering-design.md) says which node accepts writes. It deliberately allows two primaries
during a split, so the data itself must record enough history to be merged safely afterwards, without
relying on clocks, and so that every node reaches the same result whatever order it hears things in.

## Proposal

### Replicated datasets

| Dataset | Packet ID | Merge class |
| --- | --- | --- |
| Zones | The zone's name | Authoritative |
| Records, with their answers by client | The full name, whether it is a wildcard, and the type | Authoritative |
| Client groups | The group's key | Authoritative |
| Upstreams | The upstream's key | Authoritative |
| Upstream groups | The group's key | Authoritative |
| Routing rules | The domain and client group they match | Authoritative |
| Blocklist and allowlist subscriptions | The URL | Add-wins set |
| Names allowed or blocked by hand | The name, whether subdomains are included, and the client group | Add-wins set |
| Settings | The key | Authoritative |
| Node overrides | The node and the key | Authoritative |
| Users | The user name | Users, see below |
| API tokens | The token's ID | Remove-wins set |
| Session signing keys | The key's ID | Add-wins set |
| Cluster members and weights | The node ID | Authoritative |
| Blocklist content manifest | The subscription | Latest fetch wins |
| Tenures | The term and primary | Add-only |
| Changeset journal | The changeset ID | Add-only, except its state, which only moves forward |
| Safe mode state | One packet | Latest tenure wins |

**IDs are natural keys.** Wherever two items must not share a name, the name is the ID. Two sides of
a split that each create the zone `home.example.com`, or a user `alice`, then produce two versions of one
packet, which the merge rules handle, and not two packets that break a uniqueness rule. A client
group's key is chosen when it is created and never changes. Its display name can.

Not replicated: static configuration, the cluster key, node keys, the DNS cache, statistics, the query
log and each node's last known good configuration. Health is carried in heartbeats and not stored.

### Packets

| Field | Purpose |
| --- | --- |
| `type`, `id` | What the packet is, for example a list subscription |
| `schema` | Format version of the value |
| `value` | The content, as JSON |
| `version` | A version vector: a counter for each node and incarnation that has written the packet |
| `tenure` | The term and primary under which it was written |
| `origin` | The node that made the write |
| `deleted` | Marks a deletion, so that it spreads like any other change |

- **Sets are made of packets.** Each subscription or allowed name is its own packet, so two nodes
  adding different entries never conflict.
- **Versions do not use clocks.** Small boards often have no battery-backed clock, and may need DNS
  before they can set the time. A version vector also shows whether one change followed another or
  the two were made independently, which a timestamp cannot.
- **Counters come from one sequence for each node**, which never goes back to zero. A packet that is
  deleted and created again therefore always has a higher counter than any old copy of it.
- **Defaults are not stored.** Otherwise two fresh nodes would conflict over settings nobody chose.
- **Unknown types or schemas** are stored and passed on but not applied, so nodes can be upgraded one
  at a time.

### Incarnations

A node's counter must never be reused for a different value. That would happen if a node were
restored from an old disk image or VM snapshot, or discarded its database and started again: it would
issue a version that other nodes already hold, with different content, and they would never notice.

Each node therefore has an **incarnation** number, and versions name the node and incarnation
together.

- A node that starts with an empty or replaced database takes a new incarnation. The new number is
  one higher than the highest it holds itself or that any reachable member holds for it, which it
  learns in the handshake or the sync, before it may write. Its own memory is not enough: a disk
  image restored from an older incarnation would otherwise pick a number that was already used.
- A node that sees, during sync, that others hold a higher counter for its current incarnation than
  it does itself knows that it has gone back in time.
- So does a node that has received less of some other node's writes than the point below which a
  neighbour has already removed deletion markers. This catches a standby that never wrote anything
  itself. Such a node may still hold items whose deletion it can no longer learn about, including
  users that were removed.
- In both cases the node discards its database, takes a new incarnation and syncs from the
  beginning as a standby before it may write or accept a login.
- A sync from the beginning also copies the source's counts of what it has received from each node,
  and its removal points, in the same transaction as the packets. Without them the fresh copy would
  still look behind a removal point, and would be discarded again without end. The same applies to
  a node that has just joined.

### Siblings

When two versions of a packet were written independently, neither includes the other. Both are kept,
as **siblings**, until a later write includes them both.

A node never picks one sibling and throws the other away during sync. If it did, two nodes that
heard the same writes in a different order could end with the same version and different values. The
value a node **uses** is computed from the whole set of siblings by a fixed rule for the packet's
merge class, so every node with the same siblings uses the same value.

### Tenures and sides

Each time a node becomes primary it starts a **tenure**: its term and its node ID. Every write is
stamped with the tenure it was made under. A small add-only table records the parents of each tenure:
the tenure the new primary was following before, and the tenures of the nodes it collected writes from
while taking over. A tenure that follows a merge therefore has more than one parent. A node's tenure is
recorded as a parent only if taking over ended holding everything that node reported. If it ended
by timeout for that node, the node is not a parent, so writes of its that arrive later belong to
another side and can conflict, as they should.

```mermaid
flowchart LR
    r5["term 5, A"] --> r6["term 6, B"]
    r5 --> r6b["term 6, C<br/>(other side of a split)"]
    r6 --> r7["term 7, D"]
    r7 --> r8["term 8, D<br/>(after the split heals)"]
    r6b --> r8
```

Sides are worked out from the packets in conflict, using this table. Two siblings are on the **same
side** if the tenure of one is an ancestor of the tenure of the other. The sides offered to a user are
the latest tenures among the siblings in conflict that are not ancestors of one another. In the
picture, a packet written in term 6 under C and in term 7 under D has two sides: "the side that ended
with D" and "the side that ended with C".

Every node holds the same table and the same siblings, so nodes cannot disagree about who was on
which side, however and wherever the split healed. Nothing is recorded at the moment two primaries
meet.

### Changesets

One API write may change several packets. They form a **changeset**, which has an ID and is committed
in one transaction on the primary.

The changeset journal is replicated. For each changeset it holds:

- the ID, the author, the tenure and a summary
- the idempotency key of the request, so that a retry is recognised by whichever node is primary
- the previous value of each packet it changed, so that it can be reverted by whichever node is
  primary

The journal keeps recent changesets for the audit log and for safe mode in
[0007](0007-cluster-health.md).

### Sync

Heartbeats double as gossip. Each carries one hash covering the IDs, versions and **value digests** of
all the node's packets, siblings included. Covering the values means that two nodes which somehow
hold the same version with different content will see different hashes and repair it.

```mermaid
sequenceDiagram
    participant A as Node A
    participant B as Node B
    A->>B: heartbeat, hash h1
    B->>A: heartbeat, hash h2
    alt hashes match
        Note over A,B: in sync, nothing more is sent
    else hashes differ
        A->>B: packet IDs, versions and digests
        B->>A: packet IDs, versions and digests
        A->>B: packets and siblings B lacks
        B->>A: packets and siblings A lacks
        Note over A,B: each stores the round in one transaction
        Note over A,B: each then validates and builds a snapshot
    end
```

1. If the hashes match, the nodes are in sync and nothing more is sent.
2. If they differ, the nodes compare lists of packet IDs, versions and digests.
3. Only what is missing is transferred, in either direction.
4. **A sync round is stored in one transaction.** Everything received in the round is written
   together, or not at all.
5. **Storing and applying are separate.** A node always stores what it receives, so that its hash
   matches its neighbours'. It then validates the configuration as a whole and builds a snapshot. If
   that fails, it keeps serving its last valid snapshot and reports the problem. It does not refuse
   the data, which would make it sync again every few seconds for ever.

After a write, the primary sends its new hash at once instead of waiting for the next heartbeat.
Packets are transferred only between direct neighbours, and reach the rest one link at a time.

Validation is a fixed function of the packets. It gives the same result on every node of the same
version.

### Size and batching

Changes are small and rare. A packet is usually well under a few kilobytes, and the design is tuned
for that.

- A packet's value is limited to 64 KiB.
- A larger change, such as importing ten thousand records, is split into batches that each fit in one
  frame. The batches share the ID of the sync round and the receiving node stores them together once the
  last one has arrived. An incomplete round is discarded after a timeout and synced again.
- Batches are compressed when that makes them smaller.
- A sync after a long absence uses the same batching, so it never needs memory in proportion to the
  whole dataset.

### Deletions

A deletion is a packet with `deleted` set. It cannot be removed at once, or a node that was away
would bring the item back.

- Each heartbeat says how far the node has received every other node's writes, as the highest counter
  for each node and incarnation.
- A deletion marker may be removed once **every member** has received it.
- Each node remembers, for each origin, the point below which it has removed markers. If a packet
  arrives that the node does not hold, and the write that produced it is below that point for its
  origin, the packet is ignored. This stops a delayed or repeated message from bringing a deleted
  item back. Only the counter of the packet's own last write is compared, so an old packet that is
  still held and unchanged is not affected.
- Markers that may be removed are left out of the hash and out of the lists exchanged in sync, so
  that nodes which remove them at different moments still agree. One that is offered anyway is
  ignored.

An unreachable member holds this back for as long as it stays a member. That is one more reason to
remove a node that is not coming back.

### Blocklist content

List subscriptions are packets. The lists themselves are too large to be packets, and are handled as
files:

1. The primary downloads each list, normalises it and stores it compressed.
   See [0011](0011-blocklist-design.md).
2. It writes a manifest packet for the subscription: the content hash, size, entry count and when it
   was fetched.
3. A standby that sees a manifest with a hash it does not have fetches the file from a neighbour, in
   chunks, and checks the hash.
4. Each node compiles its own lookup structure from the files, with its own hash key.

```mermaid
sequenceDiagram
    participant H as List host
    participant P as Primary
    participant S as Standby
    P->>H: GET list, conditional
    H-->>P: body, streamed to disk
    P->>P: normalise, compress, hash
    P->>S: manifest packet with the content hash
    S->>S: hash not held locally
    loop chunks of at most 64 KiB, rate limited
        S->>P: get chunk
        P-->>S: binary frame
    end
    S->>S: check the hash
    P->>P: compile with its own key, swap
    S->>S: compile with its own key, swap
```

All nodes therefore block from identical lists, and only one of them needs to reach the list's host.
If both sides of a split fetched, the manifest from the higher tenure is used, because either copy is a
valid list.

A manifest is written by the primary itself and not by a user. It is recorded in the audit log, but it
is not a changeset and is not subject to probation in [0007](0007-cluster-health.md). A list that
fails to compile is simply not swapped in.

### Merging

When siblings exist, the packet's merge class decides the value in use.

```mermaid
flowchart TB
    s["A packet arrives"] --> inc{"Does one version<br/>include the other?"}
    inc -- "yes" --> later["Keep the later one,<br/>drop the earlier"]
    inc -- "no" --> same{"Same value?"}
    same -- "yes" --> comb["Keep one, with the<br/>versions combined"]
    same -- "no" --> sib["Keep both as siblings"]
    sib --> cls{"Merge class"}
    cls -- "set classes, users" --> auto["Use the value the rule picks.<br/>Record the others in the merge report"]
    cls -- "authoritative" --> prov["Use the provisional value.<br/>Halt writes to this packet.<br/>Show the conflict"]
    prov --> user["Root chooses the authoritative side"]
    user --> write["Ordinary write that includes all siblings"]
```

| Merge class | Value in use when siblings differ |
| --- | --- |
| Add-wins set | A live sibling beats a deletion. Among live siblings, the higher tenure, then the lower origin ID. |
| Remove-wins set | A deletion beats a live sibling, so revoked access stays revoked. |
| Latest tenure wins | The higher tenure, then the lower origin ID. |
| Users | A deletion wins. Otherwise the lower role wins. A password set by the shell reset in [0013](0013-administration.md) beats any other; otherwise the password from the higher tenure. |
| Authoritative | The provisional value, until a user decides. |

For every class except authoritative, the primary then writes the chosen value as an ordinary write
that includes all siblings, which removes them everywhere. The merge report entry described below is
part of the same changeset, so it cannot be lost between choosing and writing.

Only a primary writes, with one exception: the root password reset in
[0013](0013-administration.md), which must work when there is no primary.

A changeset's state in the journal is `probation`, `good` or `reverted`, in that order. A merge keeps
the later one, so two primaries in a split cannot leave it undecided. Probation is timed on the
primary's own monotonic clock.

The set classes are simple CRDTs: any two nodes that hold the same siblings use the same value, in
whatever order they received them.

Records are not merged as sets. If each side moved a host to a different address, a union would
answer with both, and one of them would be wrong.

### The merge report

Automatic rules set some writes aside: an add-wins set drops a deletion, a remove-wins set drops an
edit, and "higher tenure" drops a value. Each of these was acknowledged to some user.

Every sibling that an automatic rule sets aside is recorded in a **merge report** in the audit log:
what it was, who wrote it, under which tenure, and what was used in its place. After a merge the UI
says that a report exists and links to it. The requirement in
[0002](0002-product-requirements.md) that no change is lost silently is met in this way: a change is
either in use, in a conflict that a user must settle, or in a merge report.

### References between packets

Merging one packet at a time can leave the whole configuration inconsistent even when no single packet
conflicts. One side deletes the client group `vpn` while the other adds an answer that refers to it.
One side demotes one root user while the other removes the only other root.

Validation therefore runs as part of every merge, and its repairs are fixed rules that every node
applies in the same way:

| Problem after a merge | What every node does meanwhile | Shown as |
| --- | --- | --- |
| Something refers to a deleted client group, upstream or upstream group | The deleted item stays in use until nothing refers to it | A structural conflict naming both |
| A zone was deleted while records fall under it and under no other zone | The zone stays in use while they do | A structural conflict naming both |
| For one client, a name's alias record and another of its records both give values | The alias is used for that client | A structural conflict naming the records |
| No root user remains | The root that was demoted or removed under the highest tenure stays root | A banner on every page, as for a halting condition, because this may restore an account that was removed on purpose |
| Two members have the same name | The one with the higher node ID gets a suffix | A warning |
| More than eight members | All stay members. Membership changes other than removal halt | A halting condition |
| Two client groups contain the identical prefix | The group with the lower key is treated as the more specific | A warning |

A structural conflict is cleared by an ordinary write: restoring the group, or removing the answer
that refers to it.

Records of one name that disagree about clients are not in this table. The engine gives them a
defined result in [0010](0010-dns-engine.md), and they raise a minor assertion.

The table cannot be proved complete. Two further rules make sure that a merge never leaves the
cluster unable to repair itself:

- A node whose merged configuration fails validation for a reason the table does not cover keeps its
  last valid snapshot, reports the failure and **stays eligible**. A primary therefore still exists
  to accept the write that repairs it.
- A release may not make validation stricter for an existing packet schema. Stricter rules need a
  new schema version, so that nodes of different versions agree on what is valid.

### Choosing the authoritative side

When at least one authoritative packet has siblings that differ:

- All siblings are kept, and every node's UI and health show the conflict.
- All nodes use the same **provisional** value: the sibling from the higher tenure, or from the lower
  origin ID if the tenures are equal. This depends only on fields stored in the packets, so it does
  not change when weights change or a node is removed.
- Writes to the packets in conflict are refused. This is a halting condition in
  [0005](0005-clustering-design.md). Everything else stays writable. A conflict over the member list
  halts all writes except its own resolution.
- A user with the root role resolves it by naming the side whose data is authoritative: "keep what
  the side that ended with node D had". For each packet in conflict, the sibling with the latest
  tenure that is D's tenure or an ancestor of it is kept.
- If a split had three sides and a packet has no sibling from the chosen side, that packet stays in
  conflict for a second choice.
- The UI shows the differences first, and allows choosing dataset by dataset for anyone who wants
  finer control. The server checks that the combined result is valid before applying it.
- Resolving is an ordinary write that includes all siblings, so it spreads like any other change.
- If two primaries on the same side both wrote a packet independently, for example one failed with a
  write that had not synced and its successor wrote again, the earlier one is recorded in the merge
  report.

Packets that only one side changed are never in conflict. They are simply applied.

## Alternatives

- **Latest timestamp wins:** simple, but silently discards changes and depends on correct clocks.
- **Pick a winner during sync and discard the loser.** Simpler storage, with one row for each packet.
  It was the earlier draft, and it is wrong: nodes that hear the same writes in a different order can
  end with the same version and different values.
- **Record the sides when two primaries meet.** Several pairs of nodes can meet at the same moment
  with slightly different data, and would record different sides. Deriving sides from tenures needs no
  record of the meeting.
- **Resolve every conflict packet by packet.** Precise, but a split that touched twenty records would
  present twenty questions. Choosing a side is one decision, with the detail available on request.
- **Each node downloads its own lists**, as in the first draft. No transfer between nodes, but nodes
  can end up blocking differently if one download fails or the list changes between fetches.
- **A replicated log** of operations. Natural with a single primary, but it cannot represent two
  primaries without the same per-item versions on top.
- **Server-chosen opaque IDs.** They allow renaming without changing the key, but two sides that
  create the same name then produce two packets and a broken uniqueness rule.

## Open questions

1. Should a standby fall back to downloading a list itself if it cannot fetch it from a neighbour?
2. Is a merge report enough for values that an automatic rule set aside, or should some of them be
   conflicts that a user must settle? A name allowed by hand on one side and blocked on the other is
   the clearest case.
7. When a merge leaves no root user, should the last root be restored automatically, as proposed, or
   should resetting root from a node's shell be the only way back?
3. A conflict freezes only the packets in conflict. Is that right, or should it freeze the whole
   dataset so that nobody builds on a provisional value?
4. How long is the changeset journal kept? A suggested starting point is the last 200 changesets or
   30 days, and always everything still in probation.
5. Should resolving a conflict be open to the admin role, or root only as proposed?
6. How long may an unreachable member hold back the removal of deletion markers before the UI
   suggests removing it?
