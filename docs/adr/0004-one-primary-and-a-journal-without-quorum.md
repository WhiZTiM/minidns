# 0004: One primary and a journal, without a quorum

- Status: Proposed
- Date: 2027-01-02

## Context

minidns runs in homes and homelabs, on two or three small machines and on eight at most. One person
changes the configuration by hand, a few times a day. The nodes sit on a home network where links
drop, a node can be off for a week, and a power cut restarts all of them at once, often with a wrong
clock.

A cluster is there for two things: every node answers the same names with the same blocking, so that
one can fail or be restarted without the house noticing, and a change made in one UI reaches all of
them. When DNS fails the whole network appears to be down, so a node must always answer, and that
matters more than every node holding the newest configuration.

[RFC 0005](../rfc/0005-clustering-design.md) and [RFC 0006](../rfc/0006-clustering-data.md) hold the
design in full. An earlier design was withdrawn for being too complicated to build and to explain.
This one was reviewed independently twice, and the findings are worked into the RFCs.

## Decision

1. **No consensus protocol and no quorum.** A node that is cut off alone still accepts changes. Both
   sides of a split can therefore accept changes, and that is dealt with afterwards.
2. **One primary writes, and the standbys follow.** The primary is the eligible node of the highest
   rank. Rank is weight, then the lower node ID, and each node states its own weight in its
   heartbeat. There is no election term.
3. **Every change is one journal entry,** committed in the same SQLite transaction as the rows it
   changes. Entries form a hash chain, so two nodes whose journals end alike hold the same data. An
   entry carries the value of each item before and after the change, and no SQL.
4. **All replicated configuration is rows of one table, `item`.** The journal is the only other
   table in `cluster.db`. What a node keeps for itself is in `local.db`
   ([ADR 0003](0003-sqlite-for-storage.md)).
5. **The primary answers once a change is on its own disk.** It does not wait for a standby.
6. **A standby applies entries in order,** or loads a copy of the database, made with SQLite's
   online backup, when it cannot.
7. **After a split, the history of the primary that stays is kept.** Every other node saves its
   database to a file, takes the primary's history, and offers the primary its own changes. The
   primary makes each one again if the items it touched are unchanged. Otherwise the change is set
   aside in a list, and a person applies or discards it. Nothing is merged by a timestamp.
8. **A returning node of higher rank follows first,** and then gets the role by a handover between
   two nodes that hold the same history. A handover stops writes for a bounded time, and that stop
   never survives a restart.
9. **A node that starts alone waits** for a settle time before it claims the role or writes.
10. **The journal is pruned** by count and by bytes, so that a copy of the database always fits.
11. **Two clusters are not merged.** The nodes of one are reset and join the other.
12. **Events that need a person raise an operator alert.** How an alert reaches a person is not
    decided here.

## Alternatives considered

- **Raft, or any protocol that needs a majority.** It prevents two primaries. With two nodes there
  is no majority to have once one is gone, so losing either node would block every change, and a
  person could not add a local name during an outage.
- **Promotion by hand.** A split becomes unlikely, but the configuration is frozen until someone
  steps in.
- **Writes on every node, merged with CRDTs or by the latest timestamp.** Concurrent edits become
  routine and not an exception. Merging by time discards changes silently and trusts clocks that
  these boards do not have.
- **A journal of SQL statements.** Smaller entries, but a standby would run SQL written by another
  version, and there would be no old value to check a change against after a split, to undo it, or
  to show to a person.
- **Waiting for one standby before answering.** It narrows the window in which a change exists on
  one node only. It delays writes when a standby is slow and adds a second mode to test. The case
  it covers is already handled as the other side of a split.
- **An external store** such as etcd. A second service to install, upgrade and keep alive on a
  Raspberry Pi.

## Consequences

- A change can be accepted on any node that can be primary, during any outage.
- Two sides of a split can both accept changes. Where they touch the same items, a person decides,
  and until then the primary's value is in use. Nothing is lost without being listed.
- A change that exists only on a primary whose disk then dies is lost.
- The newest configuration is not guaranteed on a node that is cut off. It answers from what it has.
- The design depends on many sequences of failures being handled correctly. It is to be built
  together with the simulator of [RFC 0015](../rfc/0015-cluster-simulation-harness.md), and the
  invariants there are the test of it.
- Nodes are recognised by a key each makes for itself and by a shared cluster key, so nobody has to
  run a certificate authority. The cluster code that exists today uses one, and changes.
- The journal, a database saved after a split, and a backup all hold password hashes and signing
  keys, and need the file permissions of the database.
