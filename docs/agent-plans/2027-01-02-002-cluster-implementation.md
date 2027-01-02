# Build the cluster

Status: draft. No step is started.

This plan builds what [RFC 0005](../rfc/0005-clustering-design.md) and
[RFC 0006](../rfc/0006-clustering-data.md) describe, in an order in which each step can be tested
before the next one leans on it. The decision itself is in
[ADR 0004](../adr/0004-one-primary-and-a-journal-without-quorum.md), which is still `Proposed`.

The order follows one idea: **a single node is a cluster of one.** The journal, the write path and
the snapshot are built and used on one node first. A second node is then only a reader of that
journal, and the election, the handover and the handling of forks come last, each on top of parts
that already work.

## What exists

- `app/internal/db` opens and migrates `cluster.db` and `local.db`, with the `item` and `journal`
  tables of the schema. Nothing reads or writes them yet, and `serve` does not open them.
- `app/internal/cluster` connects nodes and sends heartbeats. It has no election and no journal. It
  carries JSON over HTTPS with certificates signed by a certificate authority, and it names nodes by
  the name in the certificate. The RFC asks for a cluster key, a certificate that each node makes
  for itself, node IDs taken from the public key, and framed messages on one connection.
- `app/api` has the envelope, the errors, `If-Match` and the middleware. Its description still shows
  the earlier design, as [the plan for it](2026-12-31-005-openapi-description.md) records.
- The DNS server forwards every query, and holds no snapshot of the configuration.
- [Connect Blocklists to the server](2026-12-31-003-connect-blocklists.md) also needs the server to
  open the databases and to write items. Whichever plan starts first builds step 1 here, and the
  other uses it.

## The order

```mermaid
flowchart TB
    s1["1. Items and the journal<br/>on one node"] --> s2["2. Snapshot in memory,<br/>and two benchmarks"]
    s1 --> s3["3. Simulator"]
    s1 --> s4["4. Identity, links<br/>and heartbeats"]
    s2 --> s5["5. Stream and copy"]
    s3 --> s5
    s4 --> s5
    s5 --> s6["6. Who is primary,<br/>and routing of requests"]
    s6 --> s7["7. Handover"]
    s6 --> s8["8. Forks"]
    s6 --> s9["9. Members"]
    s7 --> s10["10. Lists, API and UI"]
    s8 --> s10
    s9 --> s10
    s10 --> s11["11. Lab"]
```

Every step ends with `gofmt -l .`, `go vet ./...` and `go test -race ./...` from `app/`. No test
uses public DNS, the internet or a privileged port. Scenario and invariant numbers are those of
[RFC 0015](../rfc/0015-cluster-simulation-harness.md).

## Steps

### 1. Items and the journal on one node

A package, suggested as `app/internal/store`, that is the only writer of `cluster.db`.

- **One write path.** A request becomes a changeset: validate, then one transaction that writes the
  item rows and the journal row, then hand the changeset to whoever listens.
- **The journal row** has the `seq`, a random `id`, the chain, the `head` and the `changes` with the
  value before and after, encoded once, as it will later be sent and hashed.
- **Limits are in Go:** the size of a value, of `head` and of `changes`, 1,000 items to a changeset,
  32 answers to a record, and a request that is split into several changesets with one `batch`.
- **`If-Match` and the idempotency key.** The `ETag` is the `seq` with a digest of the value. A
  repeated key returns the first result.
- **Pruning,** by count and by bytes, with the log lines that RFC 0006 asks for.
- **Undo** of a changeset, from its `before` values.
- `serve` opens the databases in a data directory.

Done when: a test makes random changesets and checks after each that the chain is right, that
replaying the journal on an empty database gives the same items byte for byte, and that a failure in
the middle leaves neither an item without its entry nor an entry without its item.

### 2. Snapshot in memory, and two benchmarks

- The configuration in memory that the DNS path reads, behind the lookup interfaces of
  [RFC 0010](../rfc/0010-dns-engine.md), built from the database at a start.
- A changeset is applied to it by copying only the indexes it touches, and swapped in atomically.
- After a failed apply, the next snapshot is built from the database until one is valid.
- **Benchmarks,** because the design rests on two estimates:
  - the time to copy and swap the record index with 10,000 records, for one changed record
  - the memory of a whole configuration of the largest size in the RFCs

  Both are run on the smallest boards named so far as well, a Raspberry Pi Zero W and a Pi 2.

Done when: a test shows that a snapshot applied changeset by changeset equals one built from the
database, for random changesets, and the two numbers are written into RFC 0010 in place of the
estimates. If copying the index takes more than a few milliseconds on a small board, the index
needs another structure before anything is built on it.

### 3. Simulator

The harness of RFC 0015, started early so that every later step arrives with its scenarios.

- A network and a clock that a scenario controls, and the cluster code behind interfaces for the
  network, the clock and the disk.
- The invariants as functions that run after every action.
- To begin with: one node, then two nodes that only follow.

Done when: invariants 1 and 11 run on one node, and a scenario can start, stop and cut off a node.

### 4. Identity, links and heartbeats

This replaces most of `app/internal/cluster`.

- The cluster key in `config.yaml`, in its recognisable format. A private key and a certificate
  that the node makes for itself, and the node ID from the public key.
- TLS 1.3 with certificates on both sides, and the proof that both know the cluster key.
- The handshake: `hello`, `state`, `ready` and `reject` with its reasons. `features` stays in it.
- Frames with a size limit, and one link between two nodes.
- Heartbeats that are passed on, the boot counter with `your_boot`, and whether the last run ended
  with an orderly stop.
- `cluster_peer` and `node_state` in `local.db`.

Done when: scenario 19 passes, a fuzz test feeds the frame and handshake readers malformed input
without a panic or an unbounded allocation, and three nodes in a line all know each other's state.

### 5. Stream and copy

- A standby says where it is, and the primary sends what follows: `begin`, the changes, `commit`.
- The standby checks the chain and each `before`, applies the entry in one transaction, and hands it
  to its snapshot.
- A copy of the database when the stream cannot serve: made with SQLite's online backup, announced
  with its size, limited, and loaded in one transaction.
- A node fetches from any neighbour that is ahead on the same history, and never from one that is
  not on the primary's.
- Which node is primary is fixed by configuration in this step.

Done when: scenarios 20, 30, 34 and 36 pass, and invariants 3, 8 and 11 hold with a fixed primary.

To verify first: whether `modernc.org/sqlite` offers the online backup. If it does not,
`VACUUM INTO` gives a consistent and compact file, and is the fallback.

### 6. Who is primary, and routing of requests

- Eligibility, rank from the weights in heartbeats, the claim, `taking over` with its fetch and
  timeout, and following.
- The settle time for a node that starts alone, and the way for an admin to end it.
- Two primaries that meet: the one with the shorter history gives way, and otherwise the
  lower-ranked one. Without forks yet, so a fork halts in this step and is logged.
- `X-Host`, and requests passed on to the primary with a hop limit.
- The states and their error codes.

Done when: scenarios 18, 31 and 32 pass, and invariants 2, 9 and 12 hold.

### 7. Handover

- Freeze first, the offer with the boot counter, the acceptance.
- The freeze held in memory, with one deadline on the monotonic clock, and every way out of the
  table in RFC 0005.
- Three attempts, then the alert.

Done when: scenarios 24, 25 and 26 pass, and invariant 13 holds under random restarts of both nodes.

### 8. Forks

- Find the last shared entry, save the database to a file, load the primary's copy, offer what the
  primary lacks as routed requests.
- Making a change again: the table of RFC 0006 row by row, with `replay` and `aside` entries, the
  reason `depends`, the three exceptions, and the idempotency key.
- A node that becomes primary handles its own saved files.
- Changes set aside as items, and applying or discarding one.
- The operator alerts, through one small interface whose only implementation writes to the log.

Done when: scenarios 17, 21, 27, 29, 33, 35, 37, 38 and 39 pass, invariants 4, 5, 6 and 14 hold,
and the random exploration of RFC 0015 runs for an hour without a failed invariant.

### 9. Members

- Joining, with the key and the waiting state. Removing a node, and what the removed node does.
- Weights, and changes of members and weights after a split.
- The shell command that resets the root password: to the primary, or for this node only. Passwords
  hashed as [ADR 0005](../adr/0005-argon2id-for-passwords.md) says, with the time of one login
  measured on a Pi Zero W.

Done when: scenario 28 passes, and invariant 7 holds.

### 10. Lists, API and UI

- List manifests and the transfer of list files, as
  [ADR 0002](../adr/0002-nodes-sync-blocklists-and-compile-their-own.md) says. A primary that is
  alone writes no manifest.
- The cluster operations of [RFC 0008](../rfc/0008-api-design.md), and their description.
- The Cluster page, the changes that were not applied, and the banners, as the mockups show them.
  [The plan for the pages](2026-12-31-002-ui-pages.md) lists the code that is behind.
- `docs/dev-doc/` for the packages that were added.

### 11. Lab

The same scenarios on real processes in containers, with real sockets and TLS, as RFC 0015
describes, and one run on Raspberry Pi hardware with a power cut of all nodes.

## Not in this plan

- Changing the cluster key without downtime, and joining with a one-time code. Both are open
  questions in RFC 0005, and neither changes what is stored.
- How an operator alert reaches a person.
- Two-factor authentication, and HTTPS by default for the UI.
- Disk-backed lookups for the low-memory profile. The interfaces of step 2 leave room for them.

## Risks

- **The order of steps 6 to 8 is where mistakes hide.** Each adds states to the ones before. The
  simulator has to run all earlier scenarios at every step, and not only the new ones.
- **The existing cluster package has tests and a design of its own.** Step 4 replaces the transport
  under it. What it teaches about retries and silent peers is kept, and its message envelope is not.
- **The journal holds password hashes and signing keys,** and so do a saved database and a backup.
  Each file that step 1, 5 or 8 creates gets the permissions of the database, and a test checks it.
- **A step that turns out harder than the RFC says** changes the RFC first, and then the code.
