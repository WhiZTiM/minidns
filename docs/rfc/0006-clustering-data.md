# 0006: Clustering data

- Status: Draft
- Author: TBD
- Date: 2027-01-02

## Summary

The cluster has **one history**. Only the primary changes the configuration, and it records every
change as an entry in a **journal**, in the same SQLite transaction as the change itself. Each entry
is one transaction: a numbered **changeset** that lists the rows it wrote and deleted. Standbys
receive the entries in order and apply each one as one transaction. A standby that is too far behind
takes a **copy** of the primary's database, made with SQLite's online backup, and continues from the
journal position that the copy holds.

Entries are linked by a hash chain, so two nodes can tell with one comparison whether they hold the
same history. When they do not, after a split or after a primary failed with entries it had not yet
sent, one node stays primary. The others hand it the entries it lacks, take its history, and the
primary makes each of those changes again if nothing has changed underneath it. A change that cannot
be made again is set aside, listed, and the operator is told.

This replaces the draft of 2026-12-26, which gave every value a version vector and merged state
between any two nodes. The reasons are in the
[research note](../agent-research/2026-12-31-006-cluster-design-simpler.md) and under Alternatives.

## Motivation

- [0005](0005-clustering-design.md) lets only a primary write. With one writer at a time, an ordered
  journal is the natural thing to replicate, and it is what SQLite, DNS zone transfer and most
  replicated databases do.
- A home cluster is two to five nodes, a few thousand rows and a handful of changes a day. A whole
  copy of the configuration is a few megabytes at most. A design may therefore say "take the whole
  thing again" whenever that is simpler than being clever.
- Two primaries can still exist during a split, because there is no quorum. That is expected to be
  rare, and two conflicting edits during one rarer still. The design heals what it safely can, and
  asks a person about the rest. It must never lose a change without saying so.
- Small boards run from SD cards. Every commit is a sync to the card, so the design counts commits.

## Proposal

### Two databases

As in [ADR 0003](../adr/0003-sqlite-for-storage.md):

| File | Holds | Replicated |
| --- | --- | --- |
| `cluster.db` | Two tables: the configuration, and the journal of its changes | Yes |
| `local.db` | This node's own state: statistics, download state, peers' addresses, its boot counter | No |

The journal is in the same file as the rows it describes. A change and its journal entry are then
one transaction: both happen or neither does, with one sync to disk, and there is nothing to
reconcile after a power failure.

`cluster.db` holds nothing else. Nothing in it belongs to one node, so any node's file is a valid
copy for any other node. Nothing in it is derived either: indexes for the API are built in memory,
from the typed configuration that Go builds anyway. The tables are in the
[schema](../../app/sql-schema.sql).

### What is replicated

Every configured thing is one row of the table `item`: a type, an ID, and a value as JSON.

| Items | ID |
| --- | --- |
| Zones | The zone's name |
| Records, with their answers by client | The full name, whether it is a wildcard, and the type |
| Client groups, upstreams, upstream groups | The key |
| Routing rules | The domain and client group they match |
| Blocklist and allowlist subscriptions | The URL |
| Names allowed or blocked by hand | The name, whether subdomains are included, and the client group |
| Settings, and overrides for one node | The key, or the node and the key |
| Users, API tokens, session signing keys | The user name, or the ID |
| Cluster members and weights | The node ID |
| Blocklist content manifests | The subscription |
| Changes that were set aside after a split | The ID of the changeset |

- **IDs are natural keys.** Where two things must not share a name, the name is the ID. Two sides of
  a split that both create the zone `home.example.com` then change the same row, which replay
  notices, and do not create two rows that break a uniqueness rule.
- **A set is many items.** Each subscription or allowed name is its own row, so changes on two sides
  of a split usually touch different rows.
- **A deleted item has no row.** Nothing marks a deletion. A node that was away cannot bring an item
  back, because nodes never send each other rows to merge: they send journal entries.
- **Defaults are not stored**, so a release can improve them.
- **Only the primary validates.** A standby stores a value as it was sent, even of a type or schema
  it does not know. See "Mixed versions".

Not replicated: static configuration, the cluster key, node keys, the DNS cache, statistics, the
query log and each node's count of its own starts. Health is carried in heartbeats.

### The journal

One journal entry is one **changeset**: everything that one accepted request changed. It is one row
of the table `journal`.

| Column | Holds |
| --- | --- |
| `seq` | The position in the history. A 64-bit counter that goes up by one with every entry |
| `id` | A random ID. It stays the same if the change is later made again on another history |
| `chain` | The hash chain up to and including this entry |
| `head` | A small JSON object: the `id`, the primary that wrote it, its kind, the author with address and time, a summary, and the idempotency key of the request |
| `changes` | JSON, one change to a line. For each item: its type and ID, its value **before** and its value **after** |

The kinds are `user`, `system`, `reset`, `revert`, `replay` and `aside`. The time is for display
only and decides nothing. The idempotency key lets a retry be recognised by whichever node is
primary.

`head` and `changes` are stored exactly as they are sent to a standby and as they are hashed. There
is one encoding of an entry, not one for the tables and another for the wire.

A change with no `before` created the item, and one with no `after` deleted it.

- `after` is what a standby writes.
- `before` is what an undo puts back, on whichever node is primary ([0007](0007-cluster-health.md)).
  It is also the test when a change is made again after a split.
- Both together are the "what changed" view of the audit log.

**The chain.** An entry's chain is the SHA-256 of three hashes in a row: the previous entry's chain,
the SHA-256 of `head`, and the SHA-256 of `changes`. The chain before the first entry is the SHA-256
of the cluster's ID, so two clusters never share one.

- Two nodes with the same `seq` and `chain` hold the same entries with the same content, from the
  first to that one. That single comparison replaces a comparison of all the data.
- `seq` alone is not enough. After a split, both sides issue entry 103 with different content.
- The chain uses no clock and no counter other than `seq`.

### A write on the primary

```mermaid
sequenceDiagram
    participant U as Client
    participant P as Primary
    participant S as Standby
    U->>P: PUT /api/v1/dns/zones/home.example.com/names/nas
    P->>P: validate against the whole configuration
    P->>P: one transaction: write the items,<br/>append changeset 104 with its chain
    P-->>U: 200, changeset 104
    P->>S: begin 104, changes, commit 104
    S->>S: one transaction: write the items,<br/>append changeset 104
    S-->>P: ack 104
    P->>P: build a snapshot, swap it in
    S->>S: build a snapshot, swap it in
```

1. The primary validates the request against the configuration as it would be afterwards.
2. In one transaction it writes the items and appends the changeset. A failure leaves nothing.
3. It answers the client.
4. It wakes the sender for each standby, which streams the new entry.

The primary answers once the change is on its own disk. It does not wait for a standby, so a primary
that fails at the wrong moment can hold an entry nobody else has. That entry is not lost: it is
handled like the other side of a split when the node returns. Open question 1 asks whether to wait
briefly for one standby.

### The stream to standbys

A standby opens the stream by saying where it is: its last `seq` and `chain`. If the primary holds
that entry with that chain, it sends what follows, and keeps the stream open for new entries.

```json
{ "t": "begin", "seq": 104, "size": 412,
  "head": { "id": "k3f9", "primary": "<node id>", "kind": "user", "author": "ada",
            "at": 1798848000000, "summary": "Change nas.home.example.com" } }
```

```json
{ "type": "record", "id": "nas.home.example.com/1",
  "before": { "schema": 1, "value": { "ttl": 300, "answers": [{ "action": "values", "values": ["192.0.2.10"] }] } },
  "after":  { "schema": 1, "value": { "ttl": 300, "answers": [{ "action": "values", "values": ["192.0.2.11"] }] } } }
{ "type": "filter_entry", "id": "ads.example.com/0/",
  "before": { "schema": 1, "value": { "kind": "allow" } } }
```

```json
{ "t": "commit", "seq": 104, "chain": "<sha-256>" }
```

The middle block is `changes`, shown here with one change to a line. It travels as bytes, in frames
of at most 64 KiB, between `begin` and `commit`.

- **`begin` and `commit` are the transaction.** A standby starts applying at `begin` and makes
  nothing durable before it has the matching `commit`. A stream that ends in between leaves no trace,
  and the standby asks again from its last committed entry.
- **A standby checks before it commits.** Each `before` must be what the standby holds for that
  item, `seq` must be the next one, and the chain it computes must equal the chain in `commit`. Any
  mismatch means its data is not what the primary's history says it should be. It does not guess: it
  takes a copy of the database, described below.
- **Values are carried as the primary wrote them** and are never encoded again, so every node hashes
  the same bytes.
- **A large changeset spans many frames.** A changeset may change 1,000 items and its `changes` may
  be 4 MiB at most. An import of ten thousand records is therefore about ten changesets, as
  "Writing less to disk" describes.
- **An `ack` after each commit** tells the primary how far the standby is. The primary keeps this in
  memory, for the cluster page, for the handover in [0005](0005-clustering-design.md), and for
  open question 1.
- **Any node that is ahead can serve the stream.** Standbys of one primary hold the same history, so
  a standby with no direct link to the primary follows a neighbour, and the chain proves what it
  receives.

The set of operations is fixed: write an item, delete an item. The journal carries no SQL. See
Alternatives.

### Writing less to disk

`cluster.db` syncs to disk at every commit. Commits are therefore grouped wherever grouping loses
nothing:

- **One request is one changeset and one commit,** however many items it changes, up to the limit
  below.
- **A request that changes more than 1,000 items is several changesets and still one commit.** An
  import, or the delete of a client group that thousands of records name, is cut into changesets of
  at most 1,000 items, in an order in which each is valid after the ones before it: what is named
  first, what names it after, deletions last. The primary commits them in one SQLite transaction, so
  the request succeeds or fails as a whole there. Each carries the `id` of the first as `batch` in
  its `head`, so that the audit page shows them as one and an undo takes them all, newest first. A
  standby applies them one after the other, and may be between two of them for a moment. Each is
  valid, so that is a configuration which works.
- **Requests that wait together commit together.** If several writes are queued when the primary
  takes the write lock, it puts them in one SQLite transaction. Each is still its own changeset with
  its own `seq`, and each client is answered after the shared commit.
- **A standby commits in groups.** While more entries are arriving, it applies them in one SQLite
  transaction, up to a limit of entries and bytes, and commits when the stream pauses. A changeset is
  never split across two commits.
- **Work that minidns does by itself is one changeset.** A refresh of seven lists writes one `system`
  changeset with seven manifests, not seven.

### Keeping the journal short

Each node prunes its own journal by count, never by the clock. Two things are removed at different
ages:

- **The changes** (`before` and `after`), which are the bulk. Suggested: keep those of the last 1,000
  changesets, or of as many of the newest as fit in 16 MiB, whichever is fewer. The column is
  emptied in older rows. The byte budget is the setting `cluster.journal.changes_bytes`. It can be
  raised, and is always kept below the limit on a copy of the database, so that a few large imports
  cannot make the database too large to send to another node.
- **The rows themselves**, much later. What is left of one is small, and it is what lets a node that
  was away for a long time still find the last entry it shares with the primary. Suggested: the last
  50,000.

A standby that asks for entries whose changes the sender no longer keeps gets a copy of the database
instead.

Pruning is expected and is logged as information. What it costs is logged as an error, because a
clear line in the log is worth more in a bug report than a change that quietly went missing:

- **A changeset that waits to be offered and has lost its values.** It is still listed, as set aside
  with `too_old`: see "Making a change again". The log names its `id`, author and time, and the
  alert `changes_set_aside` is raised.
- **A copy of the database that is refused for its size.** The log gives both sizes, and the alert
  `cannot_follow` is raised.
- **A write that would take the database past what a copy may hold.** It is refused like any write
  over a limit, and logged.

### A copy of the database

These RFCs already use "snapshot" for the form of the configuration that Go builds in memory, so the
file is called a copy here. In replication terms it is a snapshot.

A node takes a copy when it is new, when it is too far behind for the journal, when a check in the
stream fails, when its own `cluster.db` is damaged, and when its history has forked.

```mermaid
sequenceDiagram
    participant S as Standby
    participant P as Primary
    S->>P: my head is seq 40, chain c40
    P-->>S: too old for the journal: take a copy
    P->>P: online backup of cluster.db to a temporary file
    P-->>S: copy: size, SHA-256, head seq 1812, chain c1812
    loop frames of at most 64 KiB
        P-->>S: binary frame
    end
    S->>S: check the hash, the integrity, the schema version<br/>and that the head is as announced
    S->>S: one transaction: replace both tables<br/>from the file
    S->>S: build a snapshot, swap it in
    S->>P: my head is seq 1812, chain c1812
    P->>S: begin 1813 ...
```

- **The primary makes the copy with SQLite's online backup**, a few pages at a time, so writes go on
  meanwhile. The copy is a consistent database as of one journal position, which it carries inside
  it. The driver, `modernc.org/sqlite`, provides the backup calls.
- **The standby loads it in one transaction.** It attaches the file and replaces the items and the
  journal in its own `cluster.db`. Readers carry on, and a failure leaves the standby as it was.
- **It then follows the journal from the copy's position.**
- **The copy is checked like any input from a peer:** a size limit before the transfer, the hash
  after it, SQLite's integrity check, and a schema version that this node knows. A copy that fails is
  deleted and asked for again, with increasing delays.
- One copy is made at a time. A copy is reused for other standbys while the head has not moved.

**A backup on the node itself.** The same online backup also protects a node that has nobody to copy
from. Each node writes its `cluster.db` to a backup file in the data directory, at most once a day
and only if the journal has moved since the last one, and keeps the newest. A single node whose
`cluster.db` is damaged starts from that file and says how old it is. In a cluster
the file is not needed, because a neighbour's copy is newer. This replaces the whole copy of the
configuration that `local.db` used to hold, which was rewritten after every change.

### When histories fork

Two nodes have **forked** when neither history is the start of the other. It happens in three ways:

- a split in which both sides had a primary that accepted a change
- a primary that failed holding entries it had not sent, while another node took over
- the root password reset from a node's shell while it could reach no primary, or for that node
  only ([0013](0013-administration.md))

One rule covers all three. **The primary's history stands. Every other node hands the primary what
the primary lacks, and takes the primary's history.** Which node is the primary is decided in
[0005](0005-clustering-design.md): when two primaries meet after a fork, the higher-ranked one
stays. If one primary's history is only the start of the other's, nothing has forked, and the one
with the longer history stays.

```mermaid
flowchart TB
    meet["A node starts to follow a primary"] --> cmp{"Compare seq and chain"}
    cmp -- "mine is the start of the primary's" --> ff["Follow the stream"]
    cmp -- "the primary's is the start of mine" --> fetch["The primary fetches my extra entries<br/>and appends them as they are"]
    cmp -- "forked" --> find["Find the last entry we share"]
    find --> save["Save my cluster.db as a file beside it"]
    save --> out["One transaction: load the primary's copy"]
    out --> offer["Offer the primary my later changesets,<br/>read from the saved file"]
    offer --> replay["The primary makes each change again,<br/>or sets it aside"]
```

1. **Find the fork.** The two nodes compare chains at chosen positions, halving the range each time,
   until they know the last `seq` at which they agree. That takes a handful of small messages.
2. **Save the old file.** Before a node gives up its own history it writes its `cluster.db` to a file
   beside it, with SQLite's online backup. That file now holds the only copy of the node's
   changesets after the fork.
3. **Take the primary's history,** by loading a copy of its database in one transaction.
4. **Offer what the primary lacks.** The node reads its changesets after the fork from the saved
   file, in order, and sends them to the primary. It leaves out `system` changesets. An offer is a
   routed request like a write made through the API, so it reaches a primary to which the node has
   no direct link, and the primary's answer for each `id` comes back the same way.

A node compares histories with, and loads a copy from, the primary or a neighbour whose last entry
is one that the primary has stated in a heartbeat. A neighbour that has not yet taken the primary's
history is no source: the node waits and tries again. Otherwise a node could give up its history for
one that is itself about to be given up.

There is no table of changes waiting to be offered. A changeset is still waiting if it is in a saved
file, after the fork, and its `id` is not in the journal that the node now follows. The primary
gives every changeset it handles an entry with the same `id`, so the node works this out again after
every reconnection and restart, and offers what is left. A saved file with nothing left to offer is
kept for a person to look at, and removed once two newer ones exist.

Every node on the side that gave way does this, not only its former primary. They offer the same
changesets, and the primary handles each `id` once. The changes therefore survive even if the former
primary fails straight after the split heals.

**A node that becomes primary handles its own saved files.** If the primary fails or is cut off
again before it has handled the offers, a node that gave way can end up as primary with its earlier
changes in a saved file and nobody to offer them to. It therefore puts the waiting changesets of its
own saved files through "Making a change again" below, before it accepts writes, as part of
`taking over`. Most of them are made again without anyone noticing.

If the primary's history is simply shorter than that of a node that is not a primary, nothing has
forked. The primary fetches the extra entries and appends them unchanged. They were written by a
primary of this same history, so a change of members or weights among them is appended like any
other. A new primary does this with every reachable node
before it accepts writes, which is the `taking over` state in [0005](0005-clustering-design.md).

### Making a change again

The primary handles an offered changeset through the ordinary write path, with one extra condition.

| The offered changeset | What the primary does | Journal entry |
| --- | --- | --- |
| Has an `id` that is already in its journal | Nothing | None |
| Carries an idempotency key that is already in its journal | Nothing. The client retried the request here after the first primary failed, and it was made then | `replay`, with no changes |
| Every item it touched is still as its `before` says, and the result is valid | Makes the change | `replay`, with the first author and time |
| Every item it touched already has the value it wanted | Nothing to change | `replay`, with no changes |
| An item was changed here since | Sets it aside: `changed_since` | `aside` |
| The result would not pass validation, for example it refers to an item that is gone | Sets it aside: `invalid` | `aside` |
| It touches or refers to an item that an earlier change from the same saved file touched, and that change was set aside | Sets it aside: `depends` | `aside` |
| It changes cluster members or weights | Sets it aside: `membership` | `aside` |
| No shared entry could be found, or its `before` and `after` were pruned before it could be offered | Sets it aside: `too_old`, with its author, time and summary, and without values if they are gone | `aside` |

`depends` is needed where two changes touch different items. Someone narrows the group `vpn` and
then adds a record that answers `vpn` differently. If the first is set aside, the second would still
apply cleanly, because the record is new and `vpn` exists, but to other clients than its author
meant. "Refers to" means a reference that validation checks: a client group named by a rule, the
zone of a record, the upstream group of a routing rule.

Every offered changeset ends as exactly one entry in the primary's journal, with the `id` it always
had. The journal's `id` is unique, so a changeset cannot be handled twice, however many nodes offer
it and however often. A node does not offer `system` changesets, such as list manifests: no person
made them, and the primary makes its own.

Three exceptions, all for safety:

- **A removal of a user, a token or a session signing key always applies,** whatever happened to the
  item here. Access that someone revoked stays revoked. Only a removal that would leave no root user
  is set aside, as `invalid`.
- **A shell reset of the root password always applies.** It is a changeset of the kind `reset`.
- **A change of members or weights never applies by itself.** It could change who is primary, or
  bring back a node that was removed on purpose.

The primary goes on accepting writes while it replays. A replayed change is validated against a
valid configuration, so the result is always valid. There are no repair rules.

```mermaid
sequenceDiagram
    participant P1 as pi-1, weight 200, stays primary
    participant P2 as pi-2, weight 100, was primary during the split
    Note over P1,P2: split. Both change nas.home.example.com. pi-2 also adds a blocklist
    Note over P1,P2: the link returns. pi-2 steps down and follows pi-1
    P2->>P1: my head is seq 103, chain x
    P1-->>P2: mine is seq 102, chain y
    P1->>P2: compare chains: we agree up to seq 101
    P2->>P2: save the old file. Load pi-1's copy
    P2->>P1: offer 102 (change nas), 103 (add a blocklist)
    P1->>P1: 102: nas was changed here since. Set aside, as seq 103
    P1->>P1: 103: nothing in the way, and valid. Replayed, as seq 104
    P1->>P2: stream 103, 104
    P2->>P2: apply. Both ids are in the journal now: nothing left to offer
    Note over P1,P2: same seq and chain. One change is listed for a person
```

### Changes that were set aside

A change that was set aside is an item like any other, of the type `set_aside`. Its ID is the ID of
the changeset, and its value says who made the change, on which node, why it was not made, and what
it wanted to write. The `aside` entry in the journal is the changeset that creates this item. So it
reaches every node in the ordinary way, it is in every copy, and it does not disappear when the
journal is shortened.

- The UI lists these items as "changes that were not applied", each with **Apply anyway** and
  **Discard**.
- Apply anyway is an ordinary validated changeset that writes the wanted values and deletes the
  `set_aside` item. Discard is one that only deletes it.
- Nothing is locked meanwhile. The value on the primary is in use, and other writes carry on.
- A `set_aside` item may be larger than other items, up to 1 MiB. If a set-aside changeset still
  does not fit, its item lists the items it touched without their values. Apply anyway is then not offered, and the values are in the file
  that the node saved.

The requirement in [0002](0002-product-requirements.md) that no change is lost silently is met in
this way: after a split, every acknowledged change is in use or is listed for a person.

### Telling the operator

A list in the UI is only seen by someone who opens the UI. Some events need a person soon, so the
cluster raises an **operator alert** for them.

| Alert | Raised when |
| --- | --- |
| `changes_set_aside` | A replay set at least one change aside |
| `changes_undelivered` | A node holds changes in a saved file that no primary has handled, for longer than a set time |
| `cannot_follow` | A standby cannot apply the stream or load a copy, after retries |
| `handover_failed` | A handover in [0005](0005-clustering-design.md) was given up |


How an alert reaches a person, by webhook, e-mail or a push service, is for a later RFC. Until then
the code calls one small interface, and its only implementation writes the alert to the log and
raises the matching assertion in [0007](0007-cluster-health.md), which puts a banner in the UI. An
alert is raised by the primary, or by the node it concerns when no primary can be reached. It names
the node and the changesets.

### Blocklist content

List subscriptions are items. The lists themselves are too large for the journal, and are handled as
files ([ADR 0002](../adr/0002-nodes-sync-blocklists-and-compile-their-own.md)):

1. The primary downloads each list, normalises it and stores it compressed.
   See [0011](0011-blocklist-design.md).
2. It writes a manifest item for the subscription: the content hash, size, entry count and when it
   was fetched. The manifests of one refresh are one `system` changeset. A primary that can reach no
   other member, in a cluster that has other members, does not write it. It uses the refreshed list
   itself, notes it in `list_state`, and writes the manifest once it reaches a member and is still
   primary. An automatic entry written alone would fork the history of a node that had otherwise
   only fallen behind.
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
    P->>S: changeset with the manifest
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
If both sides of a split fetched, the manifest in the primary's history is used, because either copy
is a valid list. Manifests from the other side are dropped and not set aside.

A list that fails to compile is simply not swapped in.

### Mixed versions

Nodes are upgraded one at a time, so two versions run together for a while.

- **Values are opaque to a standby.** It stores and passes on an item of a type or schema it does not
  know, and leaves it out of the snapshot it builds. It cannot become primary until it is upgraded.
- **Only the primary decides.** Validation and replay run on one node, so nodes of different versions
  never have to reach the same result independently.
- **The stream has a format version,** agreed in the handshake. The chain is computed over the bytes
  of `head` and `changes`, so a node can check it without understanding either.
- **A copy has the schema version of the node that made it.** A node migrates an older copy before
  loading it, and refuses a newer one: it keeps serving what it has and raises `cannot_follow`.
  Upgrading the standbys before the primary avoids this.

### Limits on what a peer sends

Cluster messages are untrusted input, even from a member.

The limits are checked by the program, on the primary before it accepts a change and on a standby
before it stores one. The database's schema does not repeat them, so a release can raise a limit
without a migration. A standby that is sent more than its own limits allow cannot follow until it is
upgraded, so a limit is raised in the standbys first.

| What | Limit |
| --- | --- |
| The value of an item | 64 KiB, and 1 MiB for a `set_aside` item |
| A frame | 64 KiB of content |
| The `head` of a changeset | 4 KiB |
| The `changes` of a changeset | 4 MiB |
| Items changed by one changeset | 1,000. Ten thousand records in one would be about 2.5 MB, too near the limit above |
| Answers of one record | 32 |
| Time between `begin` and `commit` | A timeout, after which the transaction is abandoned |
| The `changes` kept in the journal | Those of the last 1,000 changesets, or 16 MiB, whichever is less |
| A copy of the database | 64 MiB, announced before the transfer and enforced during it. The items and the kept journal together stay below it |
| Changesets offered by one node | Refused while 1,000 from that node are set aside and undecided. They stay in its saved file |
| Messages to find a fork | Bounded by the logarithm of the entries kept |

A message that breaks a limit or a check closes the link with a reason. It never panics and never
leaves a partial write.

## Alternatives

- **Merge state with version vectors and siblings.** The draft of 2026-12-26. Any two nodes could
  exchange data in any order and reach the same result. It needed version vectors, siblings, five
  merge classes, tenures with parents, deletion markers with removal points, incarnations, a table
  of repair rules that could not be proved complete, and a promise that every future release merges
  exactly as every past one did. It could hold a conflict open until root chose a side, and merge two
  established clusters. Neither is worth that cost in a home.
- **A table for each part of an entry,** as the schema had until this draft: one for the entry, one
  row for each change, one for set-aside changes, one for a node's outbox, and an index table for
  the API. Five tables more, each with rules for when it is written, shortened and copied. One row
  for an entry stores it as it is sent and hashed. A set-aside change as an item needs no mechanism
  of its own. The saved file is the outbox. The cost is a limit of 4 MiB for one changeset, and
  lookups by author or idempotency key that read the heads of recent rows instead of an index.
- **Node state in `cluster.db`.** The boot counter and the highest term were there, so that they
  could not be lost with `local.db`. Every copy then had to leave them out, and the file was no
  longer the same on every node. They are in `local.db` now, and
  [0005](0005-clustering-design.md) says what a node does if it loses them.
- **SQL statements in the journal.** The entry would hold the text of each `INSERT`, `UPDATE` and
  `DELETE` with its values, and a standby would execute it. It is the most general form, and it is
  how this design was first sketched. Three things count against it here. The configuration is one
  table of rows, so every statement would be "write this row" or "delete this row", which is what a
  change already says. A statement must mean the same on every version of minidns and of SQLite
  during an upgrade, with no function that depends on the node. And a standby would execute SQL that
  a peer sent, which needs an allowlist or an authorizer to be safe. A statement also does not say
  what it replaced, so a replay after a split could not tell a safe change from one that overwrites
  someone else's.
- **The journal in one file and the rows in another.** The two commits cannot be atomic, so a crash
  between them needs a marker and a redo at the next start, and every write costs two syncs to the
  SD card.
- **Replace the database file with the copy,** instead of loading it in a transaction. Fewer writes,
  but every open connection must be closed and reopened, and a crash between the renames needs its
  own recovery.
- **Undo the forked entries in place with their `before` values,** instead of loading a copy. Less
  data moves, but it is a second way of reaching the primary's state, used only in the rarest case.
  A copy is small, and that path has to work anyway.
- **Merge at the node that is about to become primary.** Every standby would then have to move to a
  rewritten history. Replaying at the acting primary means the others keep following.
- **Majority vote (Raft).** No fork can ever happen. But two nodes tolerate no failure, as
  [0005](0005-clustering-design.md) explains.
- **Latest timestamp wins.** Simple, but it discards changes silently and depends on correct clocks.
- **Each node downloads its own lists.** Nodes can end up blocking differently if one download fails
  or the list changes between fetches.
- **Server-chosen opaque IDs.** They allow renaming without changing the key, but two sides that
  create the same name then produce two rows and a broken uniqueness rule.

## Open questions

1. Should the primary wait up to about a second for one standby to acknowledge a change before it
   answers, when a standby is reachable? A stranded change then needs a crash and a lost link in the
   same second. It delays a write when a standby is slow, and a second mode has to be tested.
2. How much journal to keep: 1,000 changesets or 16 MiB with their changes, and 50,000 entries, as
   suggested?
   The audit log is limited by the same numbers.
3. Are the three exceptions right: a removal of access always applies, a shell reset always applies,
   a change of membership never applies by itself?
4. Should a name allowed on one side and blocked on the other be set aside as proposed, or should a
   rule decide?
5. Should "apply anyway" and "discard" be open to the admin role, or to root only, as
   [0013](0013-administration.md) has it?
6. How many saved files to keep after forks, and should the UI offer them for download?
7. Should a standby fall back to downloading a list itself if it cannot fetch it from a neighbour?
8. How does the copy of the database travel: in frames on the cluster link, as proposed, or by an
   HTTP `GET` with `Range`, which ADR 0002 leans towards for blocklist files?
