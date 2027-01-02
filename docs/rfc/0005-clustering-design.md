# 0005: Clustering design

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

A cluster has one to eight nodes. Among nodes that can reach each other, the eligible node with the
highest weight is the primary, and the rest are standbys. Any node accepts API requests and routes
them to the primary. Writes are refused while no primary is known. There is no voting and no quorum,
so two nodes form a working cluster, at the cost that a network split can produce a primary on each
side. When the sides meet again, one primary stays, and it makes the other side's changes again on
its own history, as described in [0006](0006-clustering-data.md). A higher-ranked node that returns
does not seize the role: the primary hands it over.

Every node keeps a link to every other node. All traffic between nodes uses TLS on port 6813.

## Motivation

- A typical home cluster is two small machines. The design has to be useful at that size.
- DNS must keep working on every node whatever the cluster is doing.
- Writes are rare and small. A short refusal of writes is acceptable if it keeps the design simple and
  the data intact, as long as the cluster heals and the error is clear.

## Proposal

### Size and roles

- At most eight members: one primary and up to seven standbys.
- Each member has a **weight**, an integer set by the administrator, as with priorities in keepalived.
  A higher weight is preferred. Ties are settled by the lower node ID, so the order is always total.
  This order is a node's **rank**.
- Each member has a unique name. `primary` and `self` are reserved and cannot be used as names.

### Eligibility

Whether a node may be primary is a separate question from whether it is healthy. A node is
**eligible** when all of these hold:

- its configuration database is writable and passes its integrity check
- it can apply every item type and schema in use
- it has caught up since it last started or regained a path to other members after having none, and
  the hold time has passed since then
- it has not been removed from the cluster
- it is not quarantined by safe mode, described in [0007](0007-cluster-health.md)

**Caught up** means that the node holds the history of the primary it follows: the same `seq` and
`chain` of the last journal entry, as defined in [0006](0006-clustering-data.md). Heartbeats carry
both. With no primary in reach, it means that no reachable node holds a history that extends this
node's own. The test covers entries written by a node that is now down: if a failed primary's last
entry reached one standby, the other must fetch it before it can be primary.

The condition is met once and then stays met. It is not tested again while the node keeps a path to
other members, so a peer that advertises entries nobody can fetch cannot take eligibility away from
every node. If it cannot be met within the taking-over timeout of rule 7, it counts as met, and what
turns up later is handled as a fork in [0006](0006-clustering-data.md). Two primaries that meet are
handled by rule 5, not by this condition.

With nobody reachable, the condition is met as soon as the startup wait in the election rules has
passed, and the hold time is skipped. A node that restarts alone, or a cluster of one, can therefore
become primary.

Eligibility does not depend on whether upstreams answer or whether port 53 is open. An internet
outage therefore does not leave the cluster without a primary, and an administrator can still add a
local record during one. Each node declares its eligibility in its heartbeat.

### Node states

| State | Meaning | Writes |
| --- | --- | --- |
| `starting` | Loading data and trying members | Refused |
| `electing` | No primary is known yet | Refused |
| `standby` | Follows a primary | Routed to the primary |
| `taking over` | Has claimed primary and is fetching the entries that extend its history from the nodes it can reach | Refused, retryable |
| `primary` | Accepts writes | Accepted |
| `handing over` | Is primary, has stopped accepting writes, and is passing the role to a higher-ranked standby | Refused, retryable |
| `halted` | A halting condition holds | Refused |

DNS is answered in every state.

```mermaid
stateDiagram-v2
    [*] --> starting
    starting --> electing: data loaded, members tried
    electing --> taking_over: eligible, and no higher-ranked eligible node is reachable
    electing --> standby: following the highest-ranked claimant
    standby --> electing: the primary is no longer reachable
    standby --> primary: the primary handed over to me
    taking_over --> primary: holds every entry that extends its history, or timed out
    taking_over --> standby: a higher-ranked claimant appeared
    primary --> standby: met a higher-ranked primary after a split
    primary --> handing_over: a higher-ranked standby is ready
    handing_over --> standby: the other node accepted
    handing_over --> primary: the handover failed
    primary --> electing: store damaged, removed or quarantined
    primary --> halted: halting condition
    standby --> halted: halting condition
    halted --> electing: condition cleared
```

### Election

There is no negotiation. Every node applies the same rules to what it hears in heartbeats.

1. **Rank** is weight, highest first, then node ID, lowest first. Each node states its own weight in
   its heartbeat, as its own member list has it, and every node ranks the others by what they state.
   Two sides of a split may have changed weights differently. This way all nodes still compare the
   same numbers, and always agree on the order.
2. **Reachable.** Node X is reachable from me if I have a recent heartbeat from X, received directly
   or passed on by another node, and that heartbeat lists me among the nodes X has heard. Requiring
   both directions means a one-way link does not count.
3. **Claim.** I claim primary if I am eligible, I follow no primary, no higher-ranked member is both
   reachable and eligible, and I have been running for at least the failure timeout plus the dial timeout. The last
   condition stops a node that has just started from claiming before it has heard anyone. A
   higher-ranked reachable node that lacks only its hold time blocks my claim as if it were
   eligible. Otherwise every cold start of the whole cluster would elect one node and replace it
   seconds later.
4. **Term.** On claiming, I take a term one higher than any I have seen, and store it on disk before
   announcing it. A primary that sees a higher term and still qualifies under rule 3 takes a new term
   above it. Without this, a higher-weight primary with a lower term would be ignored.
5. **Two primaries.** When two primaries meet, which happens after a split, the lower-ranked one
   steps down at once and follows the other. The other keeps accepting writes. A standby never makes
   a primary step down by claiming: see rule 9.
6. **Follow.** A node follows the highest-ranked reachable claimant. If there is none, it reports
   `no_primary`.
7. **Fetch before writing.** A node that claims after an election refuses writes until it has
   compared its last `seq` and `chain` with every reachable node, and has fetched the entries of any
   history that extends its own. That includes the last entries of a primary that has since failed,
   if they reached anyone. Entries held by a node with no direct link arrive through neighbours. This
   is the `taking over` state. A timeout bounds it, after which the primary proceeds. Entries that
   turn up later have forked from its history, and are made again or set aside as
   [0006](0006-clustering-data.md) describes.
8. **Return.** A node that starts, or regains a path to other members after having none, declares
   itself not eligible until it has caught up with the nodes it can reach and the hold time has
   passed. Catching up first avoids serving old configuration, and the hold time prevents flapping.
9. **Handover.** A standby that outranks the primary it follows does not claim. Once it is eligible,
   it asks the primary to hand the role over. See "Handover" below.

While a node is in `electing`, it refuses writes with the retryable error `no_primary`. It does not
queue them.

```mermaid
sequenceDiagram
    participant A as A, weight 200
    participant B as B, weight 100
    participant C as C, weight 50
    Note over A,C: A is primary, term 7
    A->>B: heartbeat
    A->>C: heartbeat
    Note over A: A fails
    Note over B,C: no heartbeat from A for 8 s. B and C still hear each other
    Note over B,C: electing, writes refused with no_primary
    B->>C: heartbeat, claims primary, term 8
    B->>C: fetch what C holds and B lacks
    Note over B: primary
    Note over C: standby of B
    Note over A: A returns, not yet eligible
    A->>B: connect, follow the journal as a standby
    Note over A: hold time, 30 s, then eligible
    A->>B: ask for a handover
    Note over B: hands over, see Handover
    Note over A: primary, term 9
    Note over B: standby of A
```

### Handover

A higher-ranked node that returns takes the role back in an orderly way. The primary stays primary,
and keeps accepting writes, until the other node holds its whole history. Only the last step stops
writes, and only for a moment.

```mermaid
sequenceDiagram
    participant H as pi-1, weight 200, returning
    participant P as pi-2, weight 100, primary, term 8
    participant S as pi-3, standby
    H->>P: follow the journal. Offer my extra changes if my history forked
    P->>P: make those changes again, or set them aside
    Note over H: caught up, hold time passed, eligible
    H->>P: handover request
    P->>S: heartbeat: handing over to pi-1
    Note over P: still accepting writes
    Note over P: pi-1 is only a few entries behind: stop accepting writes
    P->>H: the last entries
    H-->>P: ack, same seq and chain
    P->>H: handover offer, term 9
    H->>H: store term 9
    H-->>P: accept
    Note over H: primary, term 9
    Note over P: standby of pi-1
    H->>S: heartbeat: primary, term 9
```

1. **Follow first.** The returning node follows the primary like any standby. If its history forked,
   it takes the primary's history and offers the primary its extra changes, as in
   [0006](0006-clustering-data.md). All of that happens at the acting primary, so the two nodes hold
   the same history before the role moves, and no other standby has to change anything.
2. **Ask.** Once it is eligible, the node sends a handover request. The primary says in its heartbeat
   that a handover is under way, so that every node's UI can show it.
3. **Freeze.** When the node has acknowledged all but the last few entries, the primary enters
   `handing over`. It refuses writes with the retryable error `handover`, sends what remains, and
   waits for an acknowledgement of its last `seq` and `chain`.
4. **Offer and accept.** The primary offers the role with the next term. The node stores that term
   and accepts. From then on it is primary, and says so in its heartbeat. The former primary becomes
   its standby when it sees the acceptance or that heartbeat.
5. **The others follow** the new primary by rule 6. Their history does not change.

What can go wrong:

| Failure | What happens |
| --- | --- |
| The node does not catch up or acknowledge within the freeze timeout, before an offer was sent | The primary accepts writes again and counts a failed attempt |
| The node refuses the offer, for example because it is no longer eligible | The same |
| The offer was sent and no answer came | The primary stays frozen until it hears the node's answer or heartbeat, or until the failure timeout says that the node is unreachable. In that case this is a split like any other: the primary takes a new term and accepts writes again. If the node did accept, the two meet later as two primaries, under rule 5 |
| The primary fails during the handover | An ordinary election. The returning node is the highest-ranked eligible node, and claims |

After a failed attempt the node asks again, with increasing delays. From the second attempt on, the
primary freezes first and sends everything that remains while frozen, so that a busy cluster cannot
keep the node a few entries behind for ever. After three failed attempts the handover is given up.
The primary stays primary, the operator alert `handover_failed` in
[0006](0006-clustering-data.md) is raised, and nothing more is tried until one of the two nodes
restarts or their link is established again.

### Request routing

A user may connect to any node. Every API request carries a header that says which node must serve it:

| `X-Host` | Served by | Allowed for |
| --- | --- | --- |
| `primary`, or absent | The primary | Reads and writes |
| `self` | The node that received the request | Reads only |
| a node name or ID | That node | Reads only |

- The default is always the primary, so a client that knows nothing about clustering reads what it
  just wrote.
- A read served by a standby may be slightly behind the primary.
- A write addressed to anything other than the primary is refused with `write_requires_primary`.
- Node-local data such as statistics, the query log and health is read with `self` or a node name.
  Views that combine every node use the cluster endpoints in [0008](0008-api-design.md), which ask
  each node and say which did not answer.

A few requests are always served by the node that received them, whatever the header says, because
they must work when there is no primary: setup, logging in and out, reading the current session,
allowing the node to be joined, and `/healthz`. Logging in creates a signed session and writes
nothing to the replicated data. Looking up how a name would be answered defaults to the node that
received the request and not to the primary, and accepts a node name, so that a quarantined node can
be compared with the others.

```mermaid
sequenceDiagram
    participant U as Client
    participant B as B, standby
    participant C as C, standby
    participant A as A, primary

    Note over U,A: Default, a read or a write
    U->>B: PUT /api/v1/dns/zones/home.example.com
    B->>A: relay
    A->>A: check session, validate, commit
    A-->>B: result
    B-->>U: 200, c.p = A, c.s = B

    Note over U,A: A read from the node itself
    U->>B: GET /api/v1/stats, X-Host: self
    B-->>U: 200, c.p = B, c.s = B

    Note over U,A: A read from a named node
    U->>B: GET /api/v1/health, X-Host: C
    B->>C: relay
    C-->>B: result
    B-->>U: 200, c.p = C, c.s = B

    Note over U,A: A write that names a standby
    U->>B: PUT /api/v1/dns/zones/home.example.com, X-Host: self
    B-->>U: 409 write_requires_primary

    Note over U,A: No primary
    U->>B: PUT /api/v1/dns/zones/home.example.com
    B-->>U: 503 no_primary, Retry-After
```

Rules for routing:

- A routed request is addressed to one node. If no direct link to it exists, the request is passed
  through a neighbour that hears the target, with a hop limit. If the target is not what the request
  expects, for example it is no longer primary, it refuses instead of passing the request on. This
  prevents loops while nodes disagree.
- A request that is passed on lists the nodes that did so, in order. Their number is the hop count. A node
  refuses a request that lists the node itself, and one whose last listed node is not the one that delivered
  it. The earlier names cannot be verified, so they are for debugging only.
- If the target cannot be reached, the call fails with a retryable error.
- Writes carry an idempotency key. The key is stored with the changeset and replicated, so a retry
  after a timeout is not applied twice even if the primary changed in between.
- The target checks the user's session itself. Session signing keys are synced, so a session is valid
  on all nodes.
- A relayed request body is limited to a size below the frame limit, so that it always fits in one
  frame with its header.

The primary confirms a write once it is on its own disk, then announces it. If it fails before any
standby has the change, the change is not lost: it is offered to the primary when the node returns,
as [0006](0006-clustering-data.md) describes.

The response envelope and error format are in [0008](0008-api-design.md).

### Cluster key and node identity

Clustering is off until `config.yaml` contains a cluster key. Without one, the cluster port is closed.

- The key is the same on every node. It is never synced, logged or returned by the API.
- The key is always generated by the app, with 256 random bits, and written in a recognisable format.
  The app refuses a key that is not in that format. A key chosen by a person could be guessed by
  anyone able to attempt a connection, and a length check does not measure randomness.
- Each node also creates its own private key and self-signed certificate. Its node ID is the full
  SHA-256 hash of the public key, so a node cannot claim another's ID.

All data between nodes travels over TLS 1.3 on TCP port 6813, with certificates on both sides. Nodes
are recognised by public key. Certificate dates are not checked, because a node may start with the
wrong time.

After the TLS handshake, each node proves that it knows the cluster key. The proof is an HMAC, keyed
with the cluster key, over:

- a fixed label naming the protocol
- the sender's role, `dialer` or `acceptor`
- the fingerprints of both certificates
- a value exported from the TLS session (RFC 8446 section 7.5)

The key itself is never sent. The exported value ties the proof to one TLS session, so it cannot be
reused elsewhere or relayed by someone in the middle. The role and fingerprints make the two proofs
differ, so a node that does not know the key cannot pass by sending back the proof it received.
Nothing else is accepted until both proofs are checked.

### Connection handshake

Every new connection starts with this exchange, inside TLS. No other message is allowed before it
completes. "Dialer" is the node that opened the connection, and "acceptor" is the other one.

| Step | Message | Sent by | Purpose |
| --- | --- | --- | --- |
| 1 | `hello` | Dialer, then acceptor | Prove the cluster key and agree on a protocol version |
| 2 | `state` | Both | Describe the node, its cluster and its limits |
| 3 | `ready` or `reject` | Both | Accept the connection and say which one to drop, or refuse |

```mermaid
sequenceDiagram
    participant D as Dialer
    participant A as Acceptor
    D->>A: TLS 1.3, certificates on both sides
    D->>A: hello, with the dialer's proof
    Note over A: check the proof, else reject and close
    A->>D: hello, with the acceptor's proof
    Note over D: check the proof
    D->>A: state
    A->>D: state
    Note over D,A: both apply the same rules to the two states
    D->>A: ready or reject
    A->>D: ready or reject
    Note over D,A: link is up, heartbeats and sync may flow
```

**1. `hello`** contains only what is needed before the other side is trusted.

```json
{ "t": "hello", "conn": "c-81f2", "proto": { "min": 1, "max": 2 }, "proof": "<hmac>" }
```

- `conn` is a random ID for the connection, chosen by the dialer and repeated by the acceptor.
- `proto` is the range of protocol versions the node supports. Both use the highest version they
  share.
- The acceptor checks the dialer's proof before sending its own `hello`, so a stranger learns nothing
  about the cluster.

**2. `state`** is sent once both proofs are valid.

```json
{
  "t": "state",
  "intent": "link",
  "node": { "id": "<sha-256>", "name": "pi-2", "app": "0.3.0", "weight": 100 },
  "cluster": "cl-5d0e",
  "members": [ "node-a", "node-b" ],
  "primary": "node-a",
  "term": 7,
  "eligible": true,
  "head": { "seq": 104, "chain": "<sha-256>" },
  "your_boot": 213,
  "stream": { "min": 1, "max": 1 },
  "schemas": { "record": 1, "client_group": 2 },
  "features": [],
  "max_message": 1048576
}
```

- `intent` is `link` for a normal connection, or `join` when a node is added to a cluster.
- `members` is the member list as the node knows it. A node that is not on the other's list is
  refused.
- `head` is the node's last journal entry, explained in [0006](0006-clustering-data.md). Equal heads
  mean equal data, so the nodes know at once whether one of them must catch up, without waiting for
  the first heartbeat.
- `stream` is the range of journal stream formats the node supports.
- `your_boot` is the highest boot counter the node has seen from the other, or is absent. See
  "Heartbeats" below.
- `schemas` lists the newest item formats the node can apply. Newer ones are still stored and passed
  on.
- `features` lists optional abilities. Only those named by both nodes are used on the connection.
- `max_message` is the largest message the node accepts. The lower of the two values applies.

**3. `ready`** confirms the connection. If it duplicates another, the node with the lower ID names the
one it will drop:

```json
{ "t": "ready", "proto": 2, "drop": "c-3a90" }
```

Both nodes work out the answer from the same rules, so `drop` confirms the decision and does not need
to be negotiated further. See "Links" below.

**`reject`** ends the connection with a reason, which also decides when to retry:

| Reason | Meaning | Retry |
| --- | --- | --- |
| `auth` | Wrong cluster key | Slowly, and tell the user |
| `version` | No protocol version in common | Slowly, and tell the user |
| `not_member` | Not on the member list | Slowly, and tell the user |
| `wrong_cluster` | Belongs to another cluster | Never. One of the two must join the other as a new node |
| `not_expecting` | The node is not waiting to be joined | Not until the user allows it there |
| `full` | The cluster already has eight nodes | Not until the user asks again |
| `self` | The node connected to itself | Never at that address |
| `busy` | Temporarily unable to accept | Soon, with increasing delays |

**Limits.** The exchange must finish within five seconds. Until the proofs are checked, messages are
limited to 4 KiB, and the number of unfinished handshakes is capped overall and per address.

**Format and compatibility.** Every message is a length-prefixed frame. Nodes ignore fields they do not
know. `hello` and `reject` never change incompatibly, so that nodes of very different versions can
still explain why they cannot connect. The choice of JSON for these messages is discussed in
[0014](0014-development-and-testing.md).

Frames are kept small. Bulk content such as blocklist chunks is sent in frames of at most 64 KiB, and
heartbeats are sent between them, so a large transfer never delays a heartbeat.

### Creating and joining a cluster

1. The user creates a cluster on node A. This writes the cluster and its first member as items.
2. On node B, the user says that B may be joined. A node that has never been set up is in this state
   already, and its setup page offers "Join an existing cluster" beside "Set up", showing the
   address to type on A. Otherwise root turns it on for a limited time, with
   `POST /cluster/joinable` in [0008](0008-api-design.md) or the command `minidns cluster joinable`.
3. The user adds B's address on A, with a weight. A connects to B on port 6813, with `join` as its
   intent.
4. B agrees if both have the same cluster key, B is waiting to be joined, and B is not already in
   another cluster. Knowing the key is not enough: otherwise anyone who held it could make a node
   adopt their cluster and its users.
5. A registers B as a member and B syncs. If A is not the primary, it passes the registration to the
   primary like any other write.

A node that joins **discards its own configuration**, including its users, and takes the cluster's.
The UI says so before the join is confirmed.

A new member's default weight is lower than every existing member's, so adding a node never changes the
primary by accident.

If B already belongs to another cluster, the join is refused. Two established clusters are not
merged, because they share no history that changes could be replayed against. B must first leave its
cluster or be reset, and its configuration can be exported before that and imported afterwards. A
join that would exceed eight nodes is refused.

After joining, a node accepts connections only from listed members.

### Removing a node

- Removing a node locks it out. If the node was compromised or lost, the cluster key must be changed
  too, because the node still knows it.
- If the node is unreachable, or not known to have the same data as the primary, the UI warns that
  any changes made on it and not yet synced will not be replayed, and asks for confirmation.
- When a removed node next connects, it is refused with `not_member`. If its own history is the
  start of the rejecting node's, it knows it was removed: it halts, keeps its data readable and
  offers an export, so that nothing is lost without a person seeing it.
- If the two histories have forked, for example because each side of a split removed the other,
  neither side halts. They are now two clusters. To bring them together, the nodes of one side join
  the other as new nodes, after exporting whatever was changed on their side meanwhile.
- A removed node can only return by joining as a new node.

### Links

Each node keeps the member list on disk with last known addresses, so it can find the others after a
restart. It keeps one link open to every other member, and retries with increasing delays. With eight
nodes that is seven links for each node and 28 in the cluster, all idle most of the time.

```mermaid
flowchart LR
    subgraph full["All links up"]
        direction TB
        A1(("A<br/>primary")) --- B1(("B"))
        A1 --- C1(("C"))
        A1 --- D1(("D"))
        B1 --- C1
        B1 --- D1
        C1 --- D1
    end
    subgraph part["A and D cannot connect"]
        direction TB
        A2(("A<br/>primary")) --- B2(("B"))
        A2 --- C2(("C"))
        B2 --- C2
        B2 --- D2(("D"))
        C2 --- D2
        A2 -. "blocked" .- D2
    end
```

On the right, D still hears A's heartbeats through B and C, so D follows A, and requests from D to A
are passed through B or C.

A link is one long-lived TLS connection that carries messages both ways, whichever node opened it. Two
nodes may connect to each other and end up with two connections. **The one opened by the node with the
higher ID is kept.** For example, if A has the lower ID and both A->B and B->A exist:

- A drops its own connection, A->B, once the handshake on B->A is complete.
- A does not try to connect to B again while B->A is up. If B->A fails, both may try again.
- If only A->B can be established, for example because of a firewall, it is kept.

Only the node with the lower ID drops a connection, and only one it opened itself. It first sends its
`ready` naming the connection, stops starting new messages on it and lets those in progress finish.
It then sends `close` with the reason `duplicate`, so that B does not treat it as a failure. `close` is
also used with the reason `shutdown`.

If a node dials again while an older connection from it is still held, for example one that is half
open after a network fault, the newer connection replaces the older.

Node IDs are fixed, and each end has checked the other's in the TLS handshake. Both nodes therefore
always reach the same answer, whatever member list and weights each of them holds, and cannot each
drop a connection.

### Heartbeats and what is passed on

Each node sends a heartbeat to every neighbour at a fixed interval. A heartbeat carries:

- the node's ID, boot counter and a sequence number
- its state, its weight, the primary it follows, its term and whether it is eligible
- its health level and failing assertions
- the nodes it has heard recently
- the `seq` and `chain` of its last journal entry
- the protocol versions it supports

A node that receives a heartbeat passes it on to its other neighbours if it is newer than the last
one it has seen from the same origin, judged by boot counter, then sequence number.
The boot counter is a number kept on disk and raised by one each time the process starts, so that the
heartbeats of a node that has just restarted are not taken for old ones. It is not a clock. It is
kept in `local.db`, which a node may lose. Each node therefore says in the handshake the highest boot
counter it has seen from the other, and a node that hears a number no lower than its own carries on
above it. This
needs a few counters for each node and no table of message IDs. Every node therefore learns the
state of every member, even where a direct link is missing, and nothing can loop.

With eight nodes this is about 200 small frames each second across the whole cluster.

Nothing else is passed on in this way:

- **Journal entries, copies of the database and blocklist content** move only between direct
  neighbours, and reach the rest one link at a time. A node fetches from any neighbour that is ahead
  of it on the same history.
- **Routed API requests** go to one node, through a neighbour if needed, with a hop limit.

Nodes that pass a request on can read it, since TLS protects each link and not the whole path. This is
acceptable because every member already holds the full configuration.

### Self-healing and convergence

The cluster is expected to return to one primary and identical data without help, whenever that can be
done without discarding a change.

| Event | What happens by itself |
| --- | --- |
| A link fails | Both ends retry with increasing delays. Heartbeats and requests go through other nodes meanwhile. |
| The primary fails | The standbys still hear each other. The highest-ranked eligible one takes over. |
| A node returns | It follows the journal as a standby, or takes a copy of the database. If it has the highest rank, the primary hands over to it after the hold time. |
| Two primaries meet | The lower-ranked one steps down at once and follows the other. The nodes of its side hand their extra changes to the primary that stays. |
| Data differs | Heartbeats carry the `seq` and `chain` of the last journal entry. A node that is behind asks for the rest, so a missed entry is repaired on the next heartbeat. |
| A standby's database is damaged | It takes a copy of the database from a neighbour. |
| A change was made on one side of a split | The primary that stays makes it again if nothing is in its way. Otherwise the change is set aside and the operator is told. |

The cluster has converged when every reachable member reports the same primary, term, `seq` and
`chain`.
Each node shows this in its health.

### Halting conditions

Some situations cannot be repaired safely without a person. In these the affected node, or the whole
cluster, **stops accepting writes** and says why. DNS continues from the last valid snapshot.

| Condition | Scope | Cleared by |
| --- | --- | --- |
| No primary is known | Node, in `electing` | The election finishing |
| A new primary has not yet fetched the entries that extend its history | Node, in `taking over` | The fetch finishing, or its timeout |
| The primary is handing over | Node, in `handing over` | The handover finishing or failing |
| No node is eligible | Cluster | Repairing or upgrading a node |
| Safe mode is active | Writes other than those by root | See [0007](0007-cluster-health.md) |
| The node learned that it was removed from the cluster | That node | Joining as a new node |

A halted node keeps trying to heal: it keeps its links, keeps following the journal, and leaves
`halted` as soon as the condition clears.

A change that was set aside after a split halts nothing. The primary's value is in use, writes carry
on, and the change waits in a list for a person. See [0006](0006-clustering-data.md).

Resetting the root password from the node's shell is never blocked by a halting condition. See
[0013](0013-administration.md).

### Timing

Suggested starting values: heartbeats every 2 seconds, failure after 8 seconds without one, a dial
timeout of 5 seconds and a hold time of 30 seconds before a returning node takes over. With these,
writes are refused for about 10 seconds when a primary fails: the failure timeout and the fetch of
rule 7. A handover refuses writes for a second or two, and for no longer than its freeze timeout,
suggested at 5 seconds.

### Client failover

Clients are given several DNS servers through DHCP and may use any of them at any time, which is why
all nodes should block and resolve alike. A virtual IP can be added with existing tools such as
keepalived.

## Alternatives

- **Raft:** gives strong consistency and avoids split brain, but needs a majority to accept changes.
  Two nodes tolerate no failures
  ([quorum table](https://developer.hashicorp.com/vault/docs/internals/integrated-storage)), so in a
  two-node home cluster losing either one blocks changes.
- **Manual promotion:** used by
  [Technitium DNS Server](https://blog.technitium.com/2025/11/understanding-clustering-and-how-to.html).
  It makes a split less likely, but configuration is frozen until someone steps in.
- **Writes on every node:** removes routing, but makes concurrent edits routine instead of limited
  to splits.
- **A returning, higher-ranked node claims at once, and the primary steps down on seeing the claim.**
  The earlier draft. Writes were refused while the new primary collected what it lacked, and the
  role moved before anyone knew whether the node could hold it. A handover moves the role only
  between two nodes that hold the same history.
- **Rank taken from the member list.** Two sides of a split can hold different lists, and would then
  rank each other differently. A weight stated in a heartbeat is the same number for everyone.
- **Merging two established clusters.** It needs the state merge that
  [0006](0006-clustering-data.md) gave up. Export and import cover the rare case.
- **An ordered list of nodes instead of weights**, as in the first draft. Equivalent in effect. Weights
  are familiar from keepalived and let a node be added without renumbering the others.
- **Queue writes during an election.** It hides a ten-second gap, but a queued write may be applied by
  a different primary from the one that validated it. Refusing is simpler and the client can retry.
- **A spanning tree computed by the primary, with other links closed**, as in earlier drafts. It
  saves up to 21 idle connections. It was dropped for three reasons. When the primary of a star
  fails, every standby loses its only link, and each may briefly believe it is the highest-ranked
  node left. The link that heals a split belongs to neither side's tree, so both ends could close it
  before merging. And the tree needs probes and its own version numbers. Keeping every link open
  avoids all three.
- **Eligibility tied to health.** An earlier draft made an unhealthy node ineligible. Since "every
  upstream is down" is unhealthy, an internet outage would have left the cluster with no primary and
  no way to change configuration.
- **`hashicorp/memberlist` for gossip:** designed for much larger clusters. By default it uses UDP
  with its own encryption instead of TLS, and it depends on v1 of the DNS library.
- **Direct links only, with nothing passed on.** Two nodes that cannot connect directly would each see
  the other as down, which can cause a split even though a third node reaches both.
- **A cluster CA with join tokens:** avoids a shared key, but every node would have to hold the CA key,
  because any node may become primary.
- **External sync tools:** the approach of [nebula-sync](https://github.com/lovelaze/nebula-sync)
  for Pi-hole and [adguardhome-sync](https://github.com/bakito/adguardhome-sync) for AdGuard Home.
  This is an extra service to run, and native clustering is a goal of this project.

## Open questions

1. Should a returning, higher-ranked node always take over, or should this be optional, like
   `nopreempt` in keepalived?
2. Are 2, 8, 5 and 30 seconds the right timings, and 5 seconds and three attempts for a handover?
3. Should clusters of three or more be able to opt in to "writes need a majority"? It would prevent
   two primaries in those clusters, at the cost of a second mode to test.
4. Is `X-Host` the right header name? An unprefixed name could collide with a proxy's own headers.
   `X-Minidns-Host` is an alternative.
5. How should the cluster key be changed without downtime? Accepting a second, previous key for a
   while would allow nodes to be updated one at a time.
6. Should joining use a one-time code shown by the first node, instead of copying the cluster key to
   the new node by hand? It is shorter for the user: no shell on the second machine and no restart.
   It is also a second way to authenticate a node, which needs its own security review.
7. The dialer proves knowledge of the key to an acceptor it has not yet authenticated. With a
   generated key this reveals nothing useful. Is that acceptable, or should the acceptor prove first?
8. Should `X-Host` accept `all`, meaning every reachable node with the answers combined? It would
   make any node-local read cluster-wide without a second set of endpoints, but it is a fourth
   meaning for a header that otherwise names one node.
9. After a handover is given up, should it be tried again by itself after a long delay, such as an
   hour, or only after a restart or a new link as proposed?
10. Should root be able to ask for a handover to a chosen node, for planned maintenance?
