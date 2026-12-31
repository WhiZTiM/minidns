# Can the cluster's data design and tables be simpler?

- Date: 2026-12-31
- Related: [RFC 0005](../rfc/0005-clustering-design.md), [RFC 0006](../rfc/0006-clustering-data.md),
  [RFC 0007](../rfc/0007-cluster-health.md), [RFC 0015](../rfc/0015-cluster-simulation-harness.md),
  [RFC 0016](../rfc/0016-failure-modes.md), [ADR 0002](../adr/0002-nodes-sync-blocklists-and-compile-their-own.md),
  [`app/sql-schema.sql`](../../app/sql-schema.sql),
  [Messages between cluster nodes](2026-12-29-005-cluster-messages.md)

## Question

Did we overcomplicate the tables for the cluster? Can the design be simpler for a home: two to five
nodes on one LAN, a few thousand items, a handful of changes a day, one or two administrators? Which
trade-offs come with each simpler design?

Not reopened here: SQLite is the store, SQLite's WAL or pages are not replicated, and nodes sync
normalised blocklists and compile their own (ADR 0002).

## Conclusions

This is a recommendation from reading and from other systems' documentation. Nothing was built or run.

1. **Yes, the data design is heavier than this use case needs, and the cause is one decision, not the
   tables.** RFC 0006 merges *state*: any two nodes compare what they hold and each works out the same
   result. That one choice is what requires version vectors, siblings, merge classes, tenure parents,
   deletion markers with removal points, incarnations and the table of repairs. Yet RFC 0005 already
   says that only a primary writes. With one writer at a time, a simpler model is available: **one
   history, and a node that disagrees with it replays its extra changes through the ordinary write
   path.**
2. **Recommended: design B below, "one history, replay the other side".** Keep RFC 0005's election by
   weight. Make the changeset journal the thing that is replicated. A standby follows the primary's
   journal, or takes a whole copy when it cannot. When a node finds that it holds changesets the
   primary does not, the primary applies each of them as a new, validated write if the items are still
   as that change found them, and otherwise sets the change aside in a report with an "apply anyway"
   button.
3. **Tables that go:** `cluster_tenure`, `cluster_tenure_parent`, `cluster_write_progress`, and from
   `packet` the columns `sibling`, `version`, `origin` and `deleted`. `cluster_merge_report_entry`
   stays in a simpler form. `changeset_change` gains an `after` column.
4. **The concession:** after a split, a conflicting edit is no longer held open until root chooses a
   side. The value on the surviving primary stays in use, and the other is listed, with its author,
   ready to apply. The set rules (a list added on one side beats its deletion on the other) go too.
5. **A full copy of the configuration is tiny.** The earlier
   [measurement](2026-12-29-005-cluster-messages.md) put 2,500 packets at 882 KB of JSON and 36 KB
   after gzip. A design that sometimes says "just take the whole thing again" costs almost nothing
   here. Most of the machinery in RFC 0006 exists to avoid ever doing that.

## Part 1: what each table and mechanism is for

"Without it" assumes the rest of RFC 0006 stays as it is.

### Tables

| Table | Exists for | Without it |
| --- | --- | --- |
| `packet` | The configuration itself: one row for each version of each item, as opaque JSON. Requirement 3 of RFC 0002 (all nodes resolve alike) and rolling upgrades (unknown types are stored and passed on) | No configuration |
| `packet.sibling` (in the key) | Keeping two versions written independently until a later write replaces both, so that nodes hearing writes in different orders still agree (RFC 0006, "Siblings") | One row for each item. Needs a rule that picks a winner the same way on every node |
| `packet.version` | A version vector: tells "this replaced that" from "these were written independently" without clocks | Cannot detect a conflict during a state merge |
| `packet.term`, `primary_id` | The tenure of the write. Used for the provisional value, for the set rules' tie-break, and to name the sides of a split | No deterministic winner, and no sides to offer the user |
| `packet.origin` | Tie-break, and the counter compared with a removal point | Tie-break needs another field |
| `packet.deleted` | A deletion marker, so that a node that was away does not bring the item back; also keeps the last value for the repair rule "a deleted group stays in use while something refers to it" | Deleted items come back after a sync |
| `item_index` | API listing and reverse lookups without reading every packet. Derived, not replicated | Slower lists. Not a clustering table; unaffected by anything below except its `conflict` index |
| `changeset` | Audit log, idempotent retries, the unit of revert for safe mode (RFC 0007), probation state | No audit, no revert, duplicate writes on retry |
| `changeset_change` | The value of each item before the changeset, so any primary can revert it | Revert only on the node that made the change |
| `cluster_tenure` | The list of tenures, as the parent table's foreign key target | See finding 1 below: nothing reads it that is not in the other tables |
| `cluster_tenure_parent` | Works out which siblings were on the same side of a split, so root can say "keep what the side that ended with pi-1 had" | Conflicts are resolved item by item, or by a fixed rule |
| `cluster_write_progress` | Three jobs: "caught up" for eligibility and taking over (RFC 0005 rules 7 and 8), knowing when every member has a deletion marker so it can be removed, and detecting a node restored from an old disk image | Markers are kept for ever, or deleted items return; a restored node reissues old version numbers |
| `cluster_node_state` | Numbers that must never go back: incarnation, boot counter, highest term, the tenure last followed; and the index version | Heartbeats of a restarted node look old; a term can be claimed twice |
| `cluster_merge_report_entry` | Requirement 5 of RFC 0002: a write that an automatic rule set aside is listed, not lost | Silent loss after a merge |
| `cluster_peer` (local.db) | Finding other members after a restart | Slower reconnect. Harmless and tiny |

### Mechanisms

| Mechanism | Exists for | Without it |
| --- | --- | --- |
| Version vectors | Detecting independent writes with no clock. Small boards often have a wrong clock (RFC 0006, RFC 0016) | With clocks: silent loss. See [Kingsbury](https://aphyr.com/posts/299-the-trouble-with-timestamps) |
| Siblings | Convergence when a merge has no total order to fall back on | Needs a total order on writes, or a single place that decides |
| Merge classes (five) | A sensible automatic result for each kind of data: a revoked token stays revoked, a list added on one side survives | One rule for everything, with a few surprising results |
| Tenures and tenure parents | One question for the user after a split instead of twenty | Twenty questions, or none |
| Incarnations | A node restored from an old image must not reuse counters | Two different values under one version, never repaired |
| Removal points | Removing deletion markers safely | Markers for ever |
| Hash over all packets, then lists of IDs and digests | Noticing any difference and repairing it, in any topology | A missed message is never repaired |
| Repair rules for a merged configuration (seven rows) | Merging item by item can produce a whole that is invalid: a record refers to a deleted group, no root user is left | A merged cluster that cannot build a snapshot |
| Halting writes to items in conflict | Nobody builds on a provisional value | A provisional value becomes permanent by accident |
| Changeset journal | As the two tables above | |
| Derived index | As `item_index` above | |

### Findings from the inventory

1. **`cluster_tenure` has no requirement of its own that I could find.** It holds a term and a node ID
   and nothing else. Every tenure that matters is already in `packet.term`/`primary_id`, in
   `changeset`, or in `cluster_tenure_parent`. It is marked MVP, but a single node has no use for it.
2. **How the changeset journal is replicated and pruned is not specified.** RFC 0006 lists it as a
   replicated dataset, but the sync it describes compares a hash of *packets*. Rows are "removed by age
   and count" on each node, by clocks that the schema says must never decide anything. A node that
   still has a row would hand it back to one that pruned it. Packets have removal points for exactly
   this problem; changesets and merge report entries do not.
3. **Two mechanisms answer nearly the same question.** Version vectors say whether two writes were
   independent. Tenure parents say whether two writes were on the same side. Both are kept because
   neither can do the other's job in a state merge.
4. **Nothing bounds the number of siblings of one item,** or the number of entries in a version
   vector. AGENTS.md asks that cluster messages be bounded. Riak documents
   "[sibling explosion](https://docs.riak.com/riak/kv/latest/learn/concepts/causal-context/index.html)"
   as a failure in practice. Here only primaries write, so the real number is small, but the store
   accepts whatever a peer sends.
5. **The single-node MVP carries the cluster's cost.** The schema says "a single node has these too":
   sibling keys, version vectors, tenures and write progress are all in the MVP's tables.
6. **Every node must compute the same merge.** RFC 0006 needs validation and merging to give the same
   result on every node, across versions ("a release may not make validation stricter for an existing
   schema"). That is a permanent constraint on future releases, and RFC 0006 says the repair table
   "cannot be proved complete".

## Part 2: how comparable systems do it

### Verified today, from the linked pages

| System | Model | What happens to a conflicting or stranded write |
| --- | --- | --- |
| [Technitium DNS, v14 clustering](https://blog.technitium.com/2025/11/understanding-clustering-and-how-to.html) | One primary, secondaries pull configuration after a notification or on a timer. Zones travel by a catalog zone and zone transfer | Configuration changes "can be made only when the primary node is online". Promotion is a manual button that removes the old primary from the cluster |
| [nebula-sync](https://github.com/lovelaze/nebula-sync) for Pi-hole 6 | An external tool copies from one `PRIMARY` to `REPLICAS`, whole (Teleporter) or by area, on a cron schedule | The page does not say. Every sync flows from the primary |
| [adguardhome-sync](https://github.com/bakito/adguardhome-sync) | Copies from one origin to replicas on a cron schedule | The page does not say. Only origin to replica is described |
| [Gravity Sync](https://github.com/vmstan/gravity-sync), [Orbital Sync](https://github.com/mattwebbio/orbital-sync) | Pi-hole sync tools | Both are retired and archived (July 2024 and March 2025) |
| [OPNsense high availability](https://docs.opnsense.org/manual/hacarp.html) | Primary to backup, "on demand", or by a cron job on the primary | The backup is told never to hold sync settings, so that it cannot overwrite the primary |
| DNS primary and secondary: [NOTIFY, RFC 1996](https://www.rfc-editor.org/rfc/rfc1996.html), [catalog zones, RFC 9432](https://www.rfc-editor.org/rfc/rfc9432.html) | One primary. A secondary compares the SOA serial and transfers the zone, whole or as changes | Cannot arise: a secondary never writes |
| [etcd](https://etcd.io/docs/v3.5/faq/), [Consul](https://developer.hashicorp.com/consul/docs/architecture/consensus), [rqlite](https://rqlite.io/docs/clustering/general-guidelines/) (Raft) | A majority must agree to every write | Cannot arise. But all three print the same table: two nodes tolerate **zero** failures. Consul: losing quorum "typically requires manual intervention" |
| [MongoDB replica set](https://www.mongodb.com/docs/manual/core/replica-set-rollbacks/) | One primary, a log, automatic failover | A former primary that rejoins with writes nobody else has **rolls them back and writes them to files** in a `rollback` directory for a person to look at |
| [LiteFS](https://docs.fly.io/litefs/how-it-works) (contrast only) | One primary by lease, pages shipped asynchronously | A node whose history diverged is detected by a rolling checksum and "automatically snapshot from the new primary" |
| [CouchDB](https://docs.couchdb.org/en/stable/replication/conflicts.html) | Every node writes. Revision tree for each document | Both revisions are kept. One is picked "using a deterministic algorithm so that the same choice will be made on all peers"; the other is "hidden away as a conflicting revision" until the application deletes it |
| [Riak](https://docs.riak.com/riak/kv/latest/learn/concepts/causal-context/index.html) | Every node writes. Version vectors, now dotted | Siblings, which the application must resolve. Or last write wins by timestamp |
| [Syncthing](https://docs.syncthing.net/users/syncing.html) | Every device writes | The file with the older modification time is renamed to a `sync-conflict` copy, which then syncs like any file |

Also verified: Baquero's note that
[version vectors are not vector clocks](https://haslab.wordpress.com/2011/07/08/version-vectors-are-not-vector-clocks/)
(version vectors order replicas' data, and need one entry for each replica, which is how RFC 0006
uses them), and Kleppmann on
[fencing tokens](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html): a number
that only goes up, checked where the write lands, is safe where timing assumptions are not. RFC 0005's
term, stored before it is announced, is such a number.

### From memory, not re-read today

- The [Dynamo paper](https://www.allthingsdistributed.com/files/amazon-dynamo-sosp2007.pdf): the origin
  of siblings with vector clocks. Its shopping cart merges by union, so an added item is never lost
  and a deleted one can come back. RFC 0006's "add-wins set" is that trade.
- The [Raft paper](https://raft.github.io/raft.pdf): a majority for every commit; a follower whose log
  disagrees with the leader's has the disagreeing entries overwritten. Those entries were never
  acknowledged as committed, which is what makes discarding them safe there.
- Shapiro and others,
  [Conflict-free replicated data types](https://inria.hal.science/inria-00609399v1/document) (2011):
  a state merge converges if it is commutative, associative and idempotent. A last-writer-wins
  register is the simplest one, given a total order on writes.
- Kulkarni and others, [hybrid logical clocks](https://cse.buffalo.edu/tech-reports/2014-04.pdf): a
  logical clock that stays close to wall time. It still needs clocks that are roughly right.
- Kleppmann, *Designing Data-Intensive Applications*, chapter 5: last write wins "achieves convergence
  at the cost of durability".
- [cr-sqlite](https://vlcn.io/docs/cr-sqlite/intro): last-writer-wins for each column by a counter,
  not a clock, with extra clock tables for each user table. Only its introduction was verified
  ("merging different SQLite databases together that have taken independent writes"). A
  [secondary source](https://superfly.github.io/corrosion/crdts.html) gives the rule as the biggest
  column version, then the biggest value. It is a C extension, which a pure Go build with
  modernc.org/sqlite cannot load.
- dqlite: Raft with SQLite, in C. Its documentation page did not load. Not verified.
- Home Assistant and UniFi: one controller, and a backup file to restore on another machine. Not
  checked today.
- Pi-hole itself has no built-in sync between instances. A forum search did not turn up an official
  statement either way.

### What the comparison shows

- **Every home DNS product found uses one writer and a full or partial copy.** None merges.
- **Raft is the standard answer and does not fit two nodes**, as RFC 0005 already says.
- **The designs that merge (Dynamo, Riak, CouchDB) all push the hard part to the application.** RFC
  0006 is that application code: merge classes, sides, repairs.
- **MongoDB and LiteFS show the middle road**: automatic failover with no quorum-style merge. The node
  that lost keeps its stranded writes aside, and takes the winner's history. Design B below is that,
  with one improvement that is cheap at this scale: try to apply the stranded writes before setting
  them aside.

## Part 3: designs, simplest first

For scale in every scenario: pi-1 has weight 200 and pi-2 weight 100. Effort is a judgement relative to
the current design at 100, for the data side only (storage, sync, merge and their tests). The
election, links, handshake and request routing of RFC 0005 are the same in B, C and D.

### A. Fixed primary, standbys copy it

One node is the primary until a person promotes another. A standby compares a serial number and, when
it differs, fetches the whole configuration and replaces its own in one transaction. This is
Technitium's model, and DNS's own.

```sql
CREATE TABLE item (
  type TEXT NOT NULL, id TEXT NOT NULL,
  schema INTEGER NOT NULL, value BLOB NOT NULL CHECK (length(value) <= 65536),
  PRIMARY KEY (type, id)
) STRICT, WITHOUT ROWID;
-- changeset and changeset_change as today, less term and primary_id: the audit log, copied with the rest.
CREATE TABLE cluster_node_state (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  node TEXT NOT NULL,
  epoch INTEGER NOT NULL,   -- raised by each promotion, stored before it is announced
  serial INTEGER NOT NULL   -- raised by each changeset
) STRICT;
```

- **What the user loses.** pi-1 dies on a Friday. DNS keeps working on pi-2, but nobody can allow a
  site or add a record until someone opens pi-2 and presses "make this the primary". If pi-1 then
  returns, it sees a higher epoch, becomes a standby, and any change it held that never reached pi-2
  is saved to a file and reported, not merged.
- **Failure modes.** Two people promote two nodes during a split: the higher epoch wins when they
  meet, then the node ID. The other side's changes go to the file.
- **Catching up.** Always the whole copy. About 36 KB compressed for 2,500 items.
- **Mixed versions.** Values are opaque, so an old standby stores what it cannot apply. An old node
  should not be promoted.
- **Untrusted input.** One bounded stream: a limit on items, on each value and on the total.
- **Effort: about 15 to 20.**
- **Against the goals.** RFC 0002 says "the standby with the highest weight takes over within
  seconds". A gives that up.

### B. Automatic primary, one history, replay the other side (recommended)

RFC 0005 stays: election by weight, terms, routing, every node answers DNS. What changes is what a
node does with data. There is **one ordered journal of changesets**, and the items are the result of
applying it. Nodes never merge state.

```mermaid
flowchart TB
    meet["A node starts to follow a primary"] --> cmp{"Compare journals"}
    cmp -- "mine is the start of the primary's" --> ff["Fetch the changesets I lack and apply them"]
    cmp -- "the primary's is the start of mine" --> ffp["The primary fetches the changesets it lacks<br/>before it accepts writes (rule 7 of RFC 0005)"]
    cmp -- "they part ways: I hold changesets it does not" --> out["Move my extra changesets to the outbox"]
    cmp -- "no common point, or the primary no longer<br/>keeps that part of the journal" --> snap
    out --> snap["Take the primary's whole copy"]
    out --> replay["The primary replays each one"]
    replay --> chk{"Is every item it touched still<br/>as that change found it?<br/>Does it pass validation?"}
    chk -- "yes" --> app["Applied as a new changeset,<br/>with the first author and time"]
    chk -- "already has that value" --> noop["Nothing to do"]
    chk -- "no" --> aside["Set aside in the report,<br/>with 'apply anyway'"]
```

Sketch of the tables. `packet` becomes `item`:

```sql
CREATE TABLE item (
  type   TEXT    NOT NULL CHECK (type <> ''),
  id     TEXT    NOT NULL,
  schema INTEGER NOT NULL CHECK (schema >= 1),
  value  BLOB    NOT NULL CHECK (length(value) <= 65536),
  rev    INTEGER NOT NULL,                 -- seq of the changeset that last wrote it. The ETag
  PRIMARY KEY (type, id)                   -- one row for each item. A deleted item has no row
) STRICT, WITHOUT ROWID;

CREATE TABLE changeset (
  seq        INTEGER PRIMARY KEY,          -- position in the history
  id         TEXT    NOT NULL UNIQUE,      -- random, the same on every node
  chain      BLOB    NOT NULL CHECK (length(chain) = 32),  -- SHA-256 of the previous chain and id
  term       INTEGER NOT NULL,
  primary_id TEXT    NOT NULL,
  kind       TEXT    NOT NULL CHECK (kind IN ('user', 'revert', 'replay', 'aside', 'system')),
  replays    TEXT,                         -- id of the changeset from another history, for
                                           -- 'replay' and 'aside'. Makes a second replay a no-op
  reverts    TEXT,                         -- id of the changeset that a 'revert' undoes
  -- created_at, author, author_address, via_node, summary, idempotency: as today
  ...
) STRICT;

CREATE TABLE changeset_change (
  seq       INTEGER NOT NULL REFERENCES changeset (seq) ON DELETE CASCADE,
  item_type TEXT    NOT NULL,
  item_id   TEXT    NOT NULL,
  schema    INTEGER,
  before    BLOB,                          -- NULL: did not exist
  after     BLOB,                          -- NULL: deleted. New: this is what a standby applies
  PRIMARY KEY (seq, item_type, item_id)
) STRICT, WITHOUT ROWID;

-- The merge report. Rows belong to a changeset of kind 'aside', and travel with the journal.
CREATE TABLE cluster_set_aside (
  seq       INTEGER NOT NULL REFERENCES changeset (seq) ON DELETE CASCADE,
  item_type TEXT    NOT NULL,
  item_id   TEXT    NOT NULL,
  reason    TEXT    NOT NULL,              -- 'changed_since', 'invalid', 'membership', 'too_old'
  expected  BLOB,                          -- what the change found
  wanted    BLOB,                          -- what it wrote. NULL: a deletion
  PRIMARY KEY (seq, item_type, item_id)
) STRICT, WITHOUT ROWID;

-- Local. Changesets that this node holds and the primary does not, until the primary has answered
-- for each. In config.db, so that it is written in the same transaction that removes them from the journal.
CREATE TABLE cluster_outbox (
  id        TEXT PRIMARY KEY,              -- the changeset's id
  position  INTEGER NOT NULL,              -- replayed in this order
  changeset BLOB NOT NULL                  -- the changeset and its changes, as sent
) STRICT, WITHOUT ROWID;

-- cluster_node_state keeps node, boot_counter, highest_term and index_version.
-- incarnation, followed_term and followed_primary_id go.
```

How it works:

- **A write** on the primary is one transaction: the items, the changeset row and its changes.
- **A heartbeat** carries `seq` and `chain` in place of the hash over all packets and the counts for
  each node. Equal means in sync. "Caught up" in RFC 0005 becomes "my journal is not the start of
  anyone's that I can reach".
- **A standby** asks for the changesets after its own `seq` and `chain`. If the primary has that
  point, it sends them, and the standby applies each `after` in order. This is DNS's serial and
  incremental transfer. If not, the standby takes the whole copy: items, the journal that is kept,
  and the head.
- **A fork** is found when the two chains differ. The standby looks for the last changeset both hold.
  Its later ones go to the outbox, it takes the primary's history, and the primary replays the outbox.
- **Replay** is the ordinary write path with the changeset's `before` values as the precondition, the
  same check as `If-Match`. It is validated like any API write. That is the whole merge.
- **Three fixed exceptions**, all for safety. A replayed deletion of a user or token always applies,
  so that a revocation holds (invariant 6 of RFC 0015). A replayed shell reset of the root password
  always applies (RFC 0013). A replayed change to cluster members is never applied by itself.
- **Deleting** an item deletes its row. A node that was away cannot bring it back, because nodes never
  push state: a stale node can only offer old *changesets*, which fail the precondition.
- **Pruning** the journal is each node's own business, by count, since nothing is merged from it.
  Keep the small header rows far longer than the `before` and `after` values, so that a common point
  can be found after a long absence.
- **The root reset with no primary** is a local changeset on a node that is not primary: a fork of
  one entry, replayed when a primary is found. It needs no tenure of its own.

```mermaid
sequenceDiagram
    participant P1 as pi-1, primary again
    participant P2 as pi-2, was primary during the split
    Note over P1,P2: split. pi-1 edits nas.home.example.com. pi-2 edits it too, and adds a blocklist
    Note over P1,P2: the link returns. pi-2 steps down and follows pi-1
    P2->>P1: my head is seq 103, chain c2
    P1-->>P2: mine is seq 102, chain c1. We agree up to seq 101
    P2->>P2: move 102 and 103 to the outbox
    P2->>P1: replay 102 (edit nas), 103 (add blocklist)
    P1->>P1: 102: nas changed since. Set aside
    P1->>P1: 103: nothing in the way, valid. Applied as seq 104
    P1-->>P2: changesets 103 to 104, or the whole copy
    P2->>P2: apply, empty the outbox
    Note over P1,P2: same seq and chain. The UI links the report: one change set aside
```

- **What the user loses.**
  - You change the address of `nas.home.example.com` on pi-2 while pi-1 cannot see it, and someone
    changes it on pi-1 too. Today: both are kept, the record is locked, and root picks a side. With B:
    pi-1's address is in use at once, the record is not locked, and a banner says "1 change from pi-2
    was not applied", showing both values with "apply anyway".
  - You delete a blocklist on pi-1 and rename it on pi-2. Today the list survives (add wins). With B
    it stays deleted and the rename is in the report.
  - Which side wins is "the node that is primary afterwards", which is the higher weight, not "the
    later term".
  - A three-sided split is not offered side by side. Each returning node's changes are replayed in turn.
  - Merging two existing clusters (RFC 0005, "merge") is not possible: with no shared history there is
    nothing to replay against. One cluster's configuration is kept; the other is exported and imported.
  - Later changes in a replay that build on one set aside are set aside too.
- **What the user gains.** No halted writes. No "which side?" page before the cluster is usable. A
  merged configuration is always valid, because every replayed change went through validation: the
  seven repair rules of RFC 0006 are not needed, and "no root user remains" cannot happen.
- **Failure modes.**
  - A node with an outbox dies before the primary answers: those changes are lost with its disk, as
    unsynced changes are today.
  - The primary crashes in the middle of a replay: `replays` shows which are done, and the rest are
    sent again.
  - A common point cannot be found, because a node was away for longer than the headers are kept or
    its database is from elsewhere: its unmatched changesets are set aside as `too_old` and never
    applied by themselves.
  - A node restored from an old disk image is simply behind, and catches up. If it wrote something
    after the restore, that is a fork like any other. No incarnations are needed for data. The boot
    counter still orders heartbeats.
- **Catching up.** Journal from the common point, else the whole copy. One rule for a new node, a
  node back after a year, and a damaged database.
- **Mixed versions.** Values stay opaque, so unknown types and schemas are stored and passed on as
  now. Only the primary validates and decides, so nodes of different versions no longer have to
  compute identical merges. A node that cannot read the journal's format stops following and says so.
- **Untrusted input.** A changeset is bounded by its number of changes and 64 KiB for each value. A
  standby recomputes the chain and checks that each `before` matches what it holds; a mismatch means
  "take the whole copy", never a guess. The whole copy has limits on items and total size. The outbox
  and a replay are limited in number, and everything past the limit is set aside.
- **Effort: about 35 to 45.** The simulator (RFC 0015) is still worth having, with fewer invariants:
  "order does not matter" and "no resurrection" hold by construction.

An optional addition, cheap in B: when a standby is reachable, the primary waits up to about a second
for one standby to store a change before it answers. A change stranded on a failed primary then needs
a crash and a lost link at the same moment. With no standby reachable it answers as now.

### C. Every side writes, last writer wins for each item, no siblings

Keep the state merge of RFC 0006, but give every write a stamp with a total order (term, then node,
then a counter) and keep only the highest. The loser is written to the report by whichever primary
sees it.

```sql
CREATE TABLE item (
  type TEXT NOT NULL, id TEXT NOT NULL, schema INTEGER NOT NULL, value BLOB NOT NULL,
  term INTEGER NOT NULL, origin TEXT NOT NULL, incarnation INTEGER NOT NULL, counter INTEGER NOT NULL,
  deleted INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (type, id)
) STRICT, WITHOUT ROWID;
-- Still needed: cluster_write_progress with removal points, incarnation in cluster_node_state,
-- changeset and changeset_change (and an answer to how they are replicated and pruned),
-- cluster_merge_report_entry.
```

- **What the user loses.** The same conflict as above: the address from the higher term is used. The
  other may or may not reach a report. Without a version vector a node cannot tell "this replaced
  mine" from "this was written without seeing mine", so either every overwrite across terms is
  reported or none is. Keeping the vector to tell them apart brings back half of D.
- **Failure modes.** A record that refers to a group deleted on the other side still merges into an
  invalid whole, so the repair rules stay. Deletion markers, removal points and incarnations stay.
- **Catching up, versions, input.** As D.
- **Effort: about 60 to 70.** It removes siblings, sides and the conflict pages, and keeps the rest.
- **Verdict.** More machinery than B for a worse result. Not recommended.

### E. Majority vote (Raft)

Either a library such as `hashicorp/raft`, or rqlite's approach of a replicated log of statements.

- **What the user loses.** With two nodes, when either is down nobody can change anything, and
  recovering means a manual procedure. Three nodes are needed to tolerate one failure. No conflict
  can ever happen.
- **Tables.** `item`, the audit tables, and the library's own log store. None of the cluster tables.
- **Effort.** Low for the data side with a library, but a new core dependency (which needs its own
  ADR and a look at binary size), and RFC 0005's election would be replaced, not kept.
- **Verdict.** Right for three or more nodes that want it, wrong as the only mode for "two small
  machines". It could be an optional mode later (RFC 0005, open question 3). B's journal is already
  the shape that a majority rule needs.

### D. The current design

As RFC 0006. Effort 100.

- **What the user gets that B does not.** A conflict is held open until root chooses, so nothing
  provisional is built on. One choice covers a whole side. Set data merges by its own rules. Two
  clusters can be merged. Nodes can exchange data in any topology, without a primary.
- **What it costs.** Everything in part 1, the two unspecified areas in findings 2 and 4, a repair
  table that "cannot be proved complete", and a rule that every future release must merge exactly as
  every past one did.

**If D is kept, it can still be trimmed** without changing its model:

- Drop `cluster_tenure`; derive it.
- Make the provisional value final for every class and write the loser to the report. Halting, the
  conflict pages, and `cluster_tenure_parent` then go, because nobody is asked for a side.
- Replicate the journal as packets, so that it inherits removal points, or stop replicating it and
  accept that only the node that made a change can revert it.
- Bound siblings for each item and entries for each version vector.

### Side by side

| | A | B | C | E | D |
| --- | --- | --- | --- | --- | --- |
| Primary fails, two nodes | Manual promotion | Takes over in seconds | Seconds | No writes | Seconds |
| Writes on both sides of a split | No | Yes | Yes | No | Yes |
| Conflicting edit | Loser saved to a file | Loser in a report, one click | Loser maybe in a report | Cannot happen | Held for root |
| Merged whole can be invalid | No | No | Yes, repair rules | No | Yes, repair rules |
| Deletion markers, removal points | No | No | Yes | No | Yes |
| Incarnations for data | No | No | Yes | No | Yes |
| Every node must merge identically | No | No | Yes | No | Yes |
| Cluster tables in `config.db` | 1 | 3 | 3 | 1, and the library's | 5 |
| Effort, data side | 15 to 20 | 35 to 45 | 60 to 70 | Low, with a dependency | 100 |

## Part 4: recommendation

**Adopt B.** It keeps what RFC 0002 promises a home user: two nodes are a useful cluster, the standby
takes over in seconds, either side of a split can still be changed, and no acknowledged change is lost
silently. It reaches that with one idea that a contributor can hold in their head: *there is one
history; anything else is replayed onto it or listed.*

### Concessions to accept

1. **Conflicts are settled at once, not held.** The primary's value stays; the other is in a report
   with "apply anyway". Requirement 5 of RFC 0002 needs rewording: "in use, or listed in a report".
2. **The higher-weight node's side wins a true conflict.**
3. **No add-wins rule for lists and names.** A deletion on the winning side stands.
4. **No merge of two established clusters.** Export and import.
5. **No side-by-side choice of a whole side**, and no choosing dataset by dataset. The report is a list.
6. **A longer audit trail after a split**: replayed changes appear as new changesets that name the
   original.
7. **A very long absence** (beyond the kept headers) ends in "your changes are listed, none applied".

### What goes, merges or changes

| Today | Under B |
| --- | --- |
| `packet` | `item`: drops `sibling`, `version`, `term`, `primary_id`, `origin`, `deleted`; gains `rev` |
| `changeset` | Gains `seq`, `chain`, `replays`, `reverts`. `state` can be worked out: reverted if a revert names it, good below a mark the primary keeps |
| `changeset_change` | Gains `after` |
| `cluster_tenure` | Gone. The term stays in `changeset` and `cluster_node_state` |
| `cluster_tenure_parent` | Gone |
| `cluster_write_progress` | Gone. One `seq` and `chain` replace the counts and the removal points |
| `cluster_node_state` | Loses `incarnation`, `followed_term`, `followed_primary_id` |
| `cluster_merge_report_entry` | `cluster_set_aside`, simpler |
| (none) | `cluster_outbox`, local |
| `item_index` | Unchanged, less the `conflict` index |
| `cluster_peer`, all of `local.db` | Unchanged |

In the RFCs: 0006 is rewritten and becomes much shorter (no siblings, sides, merge classes, deletion
markers, incarnations or repair table). 0005 keeps its election; "caught up" and rule 7 are restated
with `seq` and `chain`; "merge" as an intent goes. 0007 is unchanged in behaviour. 0008 loses the
conflict preview, resolve and export paths and keeps the merge reports. 0015 loses invariants 5 and
11 as tests and keeps them as properties. The clustering design needs an ADR (AGENTS.md); this note is
only the case for one.

### Keep whatever is decided

- Items as opaque JSON rows with natural keys, one item for each member of a set. This already makes
  most changes on two sides touch different rows.
- The changeset journal with `before` values: audit, retries and safe mode need it in every design.
- Terms stored on disk before they are announced, and no wall clock in any ordering decision.
- Unknown types and schemas stored and passed on. Storing separate from applying, with the last valid
  snapshot kept.
- The boot counter, the check that the database matches the node's key, and `local.db` apart from
  `config.db`.
- The `list_manifest` item and ADR 0002. Under B a manifest is a `system` changeset, pruned sooner
  than the rest.
- The rule from the [messages research](2026-12-29-005-cluster-messages.md) that a value is
  normalised once when written. B needs it for `before` comparisons.
- The simulator of RFC 0015, smaller.

## Part 5: questions only the maintainer can answer

1. **Must the configuration be changeable on both sides of a split?** If "DNS keeps answering
   everywhere, and changes can wait for a person" is enough, design A is a fifth of the work.
2. **Is "the surviving primary's value is used, the other is one click away" acceptable** in place
   of "locked until root chooses"? This is the main concession of B.
3. **Which side should win a true conflict:** the higher weight (proposed, predictable), or the side
   with more changes since they parted?
4. **Is merging two established clusters a real journey,** or is "join discards the joiner's
   configuration" enough?
5. **Should the primary wait briefly for one standby before it answers a write?** It makes a stranded
   change very unlikely, for up to a second of delay when a standby is slow.
6. **Are the three fixed exceptions right:** a replayed removal of a user or token always applies, a
   shell reset always applies, a membership change never applies by itself?
7. **How long to keep the journal:** the values (RFC 0006 suggests 200 changesets or 30 days) and the
   small headers (proposed: years, by count).
8. **Would clusters of three or more want an optional majority mode later?** It affects nothing now,
   but B leaves the door open.

## Verified, inferred, not verified

**Verified** by reading today: everything in the first table of part 2, the two notes under it, and
every statement about RFCs 0002, 0005, 0006, 0007, 0013, 0015, 0016, ADR 0002 and
`app/sql-schema.sql` as they stand in the working tree. The size of a full copy is from the
[earlier measurement](2026-12-29-005-cluster-messages.md), not measured again.

**Inferred:**

- That design B converges and loses nothing silently. The argument is that every node ends with the
  primary's journal, and every changeset outside it is replayed or set aside before it is dropped. It
  has not been modelled, prototyped or run in a simulator.
- That the repair rules of RFC 0006 are unnecessary under B, because a replayed change is validated
  against a valid configuration.
- The effort figures. They are a reader's judgement of relative size, not a count of anything.
- That a split in which a person edits on both sides is rare in a home. No data.
- That nebula-sync and adguardhome-sync overwrite changes made on a replica. Their pages describe
  only one direction and do not say.

**Not verified:**

- The Dynamo, Raft, CRDT and hybrid logical clock papers were cited from memory; the two PDFs fetched
  could not be read as text.
- cr-sqlite's merge rule beyond its introduction, and dqlite entirely.
- Whether Pi-hole has an official position on syncing instances.
- How B behaves with real SQLite on an SD card when a whole copy replaces a few thousand rows. It
  should be one small transaction, and only rows that differ need writing.
- The existing code in `app/internal/cluster` was searched, not reviewed. It has envelopes, members
  and heartbeats, and no storage, sync or merge code, so no design above is cheaper because of it.
