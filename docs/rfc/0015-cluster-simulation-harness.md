# 0015: Cluster simulation harness

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

Two harnesses test clustering. The **simulator** runs several nodes inside one test process, with a
virtual network and virtual clocks that a scenario controls. It is fast, deterministic and can explore
thousands of failure sequences. The **cluster lab** runs real binaries in Docker containers, with real
sockets and faults injected from outside. It is slower and checks that the real thing behaves like the
simulated one. Both run the same scenarios and check the same invariants.

## Motivation

The clustering design in [0005](0005-clustering-design.md) allows two primaries during a split, and
[0006](0006-clustering-data.md) relies on making one side's changes again on the other's history
afterwards. Whether that is safe depends on behaviour under failures that are rare
in normal use: one-way links, clocks that jump, a node that restarts in the middle of a sync. These
have to be produced on demand and repeated exactly.

## Proposal

### What a scenario can do

| Area | Actions |
| --- | --- |
| Nodes | Start, stop cleanly, kill, restart with or without its data, upgrade to another version |
| Links | Cut between two nodes, cut in one direction only, partition into groups, heal |
| Network quality | Delay, jitter, loss, duplication, reordering, bandwidth limit |
| Time | Move one node's clock forwards or backwards, make clocks drift apart, pause a node |
| Disk | Fill it, make writes fail, damage the database file |
| Workload | API writes to any node, DNS queries to any node, list updates |
| Upstreams | Make them slow, fail, or return chosen answers |

A scenario is Go code, a sequence of actions and checks:

```go
func TestSplitThenHeal(t *testing.T) {
    c := sim.NewCluster(t, sim.Nodes(3), sim.Seed(42))
    c.WaitConverged()

    c.Partition([]string{"a"}, []string{"b", "c"})
    c.Advance(30 * time.Second)
    c.Node("a").API().AddAllowedName("a.example.com")
    c.Node("b").API().AddAllowedName("b.example.com")

    c.Heal()
    c.WaitConverged()
    c.AssertAllowed("a.example.com", "b.example.com")
    c.AssertInvariants()
}
```

The same scenario runs on the simulator or the lab, chosen by which implementation of the cluster
handle is passed in.

### Invariants

Checked continuously where possible, and always at the end of a scenario:

1. **DNS always answers.** A running node with a valid snapshot answers every query, whatever the
   cluster state.
2. **One primary after settling.** Among nodes that can reach each other, there is at most one primary
   once the election timings have passed, and exactly one if any of them is eligible.
3. **Convergence.** After all faults are healed and settling time has passed, all nodes have the same
   last journal entry, by `seq` and `chain`, and the same primary.
4. **No silent loss.** After convergence, every write that was acknowledged is in use or is listed as
   set aside. The one exception is a node with more changes than the primary accepts from one node,
   which must have raised an alert and kept its saved file.
5. **No resurrection.** A deleted item does not come back unless a later change creates it again.
6. **Revocations hold.** A user or token removed on either side of a split is removed after it heals.
7. **Membership.** No join is accepted that would make more than eight members. A change of members
   or weights made on the side of a split that gave way is never applied without a person.
8. **Same blocking.** After convergence, every node gives the same answer for the same name and
   client.
9. **Refusals are clear.** Every refused write has an error code that matches the node's state.
10. **Bounded resources.** No queue or memory use grows without limit during a long fault.
11. **One history.** Two nodes with the same `seq` and `chain` hold the same items, byte for byte. A
    standby's journal is always the start of its primary's, unless the standby is loading a copy.
12. **Always repairable.** Whenever at least one node is running with an intact database that its
    version can apply, some node is eligible to be primary, once the settle time has passed. A node
    that is too old for the items in use says so, and is repaired by upgrading it.
13. **A handover is safe.** Whatever fails during a handover, including a restart of either node,
    writes are accepted again within the freeze timeout, and two nodes that can reach each other are
    never both primary once the timeouts have passed.
14. **Always valid.** The configuration in use on any node passed validation on a primary.

### The simulator

Nodes are ordinary node values built with simulated dependencies from
[0014](0014-development-and-testing.md).

```mermaid
flowchart TB
    sc["Scenario or random generator, seeded"] --> sched["Scheduler:<br/>one ordered queue of events,<br/>global virtual time"]
    subgraph proc["One test process"]
        sched --> net["Virtual network:<br/>deliver, delay, drop,<br/>duplicate, reorder, partition"]
        sched --> clk["Clock for each node:<br/>virtual time plus an offset"]
        net <--> na["Node A"]
        net <--> nb["Node B"]
        net <--> nc["Node C"]
        clk --> na
        clk --> nb
        clk --> nc
        na --> da[("SQLite,<br/>temp dir")]
        nb --> db[("SQLite,<br/>temp dir")]
        nc --> dc[("SQLite,<br/>temp dir")]
    end
    na --> inv["Invariant checks"]
    nb --> inv
    nc --> inv
    inv --> res["Pass, or failing seed<br/>shrunk and saved"]
```

- **Virtual network.** An in-memory transport implements the same dial and listen interface as the
  TLS transport. Each message passes through a scheduler that applies the current rules for that pair
  of nodes: deliver, delay, drop, duplicate or reorder. Authentication is replaced by a check of node
  identity, so the TLS code itself is covered by other tiers.
- **Virtual clocks.** Each node has its own clock. The simulator keeps a global virtual time and an
  offset for each node, which is how one node's clock is moved or made to drift. Timers fire when
  virtual time reaches them. Nothing sleeps, so thirty simulated minutes take milliseconds.
- **Determinism.** One scheduler decides the order of all events from a seed. The same seed gives the
  same run. To make this possible, node logic runs as state machines stepped by the scheduler, and
  not as free-running goroutines.
- **Storage.** Each node has a real SQLite database in a temporary directory, so restarts and damaged
  files are real. Write failures are injected through the file system interface.
- **Random exploration.** Besides written scenarios, a generator produces random sequences of actions
  from a seed and checks the invariants after each. A failing seed is shrunk to a shorter sequence and
  saved as a regression test.

What the simulator does not cover: TLS and the handshake proof, real socket behaviour, the operating
system's page cache, and real time. The lab covers those.

### The cluster lab

```mermaid
flowchart TB
    ctl["Controller: the test process"]
    subgraph docker["Docker network"]
        subgraph ca["Container A"]
            a["minidns, lab build"] --- fa["Packet filter and<br/>traffic control rules"]
        end
        subgraph cb["Container B"]
            b["minidns, lab build"] --- fb["Packet filter and<br/>traffic control rules"]
        end
        subgraph cc["Container C"]
            c["minidns, lab build"] --- fc["Packet filter and<br/>traffic control rules"]
        end
        fa <-- "TLS, port 6813" --> fb
        fb <--> fc
        fa <--> fc
        fu["Fake upstream and list host"]
    end
    ctl -- "start, stop, kill" --> docker
    ctl -- "set link rules" --> fa
    ctl -- "API with X-Host: self,<br/>DNS queries, clock offset" --> a
    ctl -- "scripted answers" --> fu
    a --> fu
```

- **Topology.** One container for each node from the real image, on a Docker network, each with its
  own data volume. A controller process, the test itself, drives everything.
- **Link faults.** The controller applies packet filter and traffic control rules inside each node's
  network namespace: drop traffic to a peer, in one direction if wanted, or add delay and loss.
  Disconnecting a container from the network is the coarse alternative.
- **Node faults.** Stop, kill and restart containers. Replace the image to simulate an upgrade.
- **Disk faults.** A small volume that can be filled, and files that can be damaged while the node is
  stopped.
- **Time.** Containers share the host's clock, so it cannot simply be changed for one of them. A lab
  build of the binary, made with a build tag, includes a control endpoint that sets an offset on the
  node's clock interface. The production build does not contain this endpoint.
- **Observation.** The controller uses the public API with `X-Host: self` to read each node's own
  view, sends DNS queries to each node, and collects logs when a scenario fails.

Timings in the lab are real, so scenarios use shortened heartbeat and hold settings to keep runs
short.

### Scenarios to write first

1. Two nodes: the primary fails, and returns.
2. Two nodes: split, a write on each side to different items, heal. Both are in use.
3. Two nodes: split, a write on each side to the same record, heal. One is in use, the other is set
   aside, and "apply anyway" puts it in use.
4. Three nodes in a line where the ends cannot reach each other: heartbeats passed on, requests
   relayed, and a primary that must fetch a distant node's entries before it accepts more.
5. A one-way link between the primary and a standby.
6. The highest-weight node flaps every few seconds.
7. A standby is offline for a long time, with many changes and deletions meanwhile.
8. A removed node tries to return.
9. A node's clock jumps a year forwards, and another's a year backwards.
10. A node is killed in the middle of the stream, between `begin` and `commit` of a large changeset,
    and while it loads a copy of the database.
11. Eight nodes with random partitions and healing for a simulated day.
12. Each side of a split adds a node. Neither addition is applied on the other side without a person.
13. A node whose process fails to start three times: it forwards only, follows the journal and is
    not primary while another member is eligible.
14. Mixed versions: a newer primary writes an item type an older standby does not know, and an older
    standby is offered a copy with a newer schema.
15. A blocklist update during a split.
16. Two links between the sides of a split heal in the same second.
17. A node is restored from an old copy of its disk: one that had been primary and writes again
    before it meets the others, and one that never wrote anything.
18. A node restarts alone while every other member is down. It waits for the settle time and then
    becomes primary, or at once when an admin ends the wait. A cluster of one does not wait.
19. A restarted node's heartbeats are accepted at once by nodes that saw its earlier ones.
20. A node that missed a deletion returns after the journal was pruned. It takes a copy, and the
    item stays deleted.
21. Two sides of a split each make a change that is valid alone and invalid together: one deletes a
    client group, the other uses it. The second is set aside as invalid.
22. A change to an upstream that does not answer: refused with `check_failed`, and saved with
    `unchecked`. A revert of it restores the values from before.
23. An internet outage follows a change: nothing is reverted and a primary remains.
24. The highest-weight node returns while writes keep arriving: the handover completes, and no write
    is lost or applied twice.
25. A handover in which the link fails after the offer was sent, one in which the primary is killed
    while frozen, one in which the returning node restarts while the primary is frozen, and one in
    which the acceptance arrives just after the freeze timeout.
26. A handover that fails three times: the primary stays, and an alert is raised.
27. A primary is killed after it answered a write and before it sent it. It returns, and the change
    is made again.
28. The root password is reset from the shell of a standby: with a primary, without one, and for
    that node only.
29. The former primary of the side that gave way fails straight after a split heals. Another node of
    its side delivers the changes.
30. A standby's item is changed behind the journal's back. The next entry that touches it fails its
    check, and the standby takes a copy.
31. A power cut: every node starts, and each hears the others only minutes later, in any order. No
    node claims during the settle time, and no history forks. With a list refresh due on each.
32. A higher-ranked node that was away claims alone after its settle time, and then meets the
    primary, whose history is longer. It gives way despite its rank, catches up, and gets the role
    by a handover. No node loads a copy.
33. A node gives way after a split, and becomes primary before its changes were handled. It handles
    its own saved file, and every change is in use or set aside.
34. Large imports fill the journal. Its changes are pruned by bytes, a copy still fits, and a new
    node can join.
35. A change waits in a saved file whose values were pruned. It is listed as `too_old`, and an
    error is logged.
36. A standby cannot apply one changeset and can apply the next. Its snapshot is built from the
    database, and it answers as the primary does.
37. A client retries a create after the primary failed, on the new primary. The first primary
    returns and offers its entry. The item exists once.
38. A node with no direct link to the primary gave way after a split. Its offers reach the primary
    through a neighbour, and it never loads a copy from a neighbour that has not yet given way.
39. A form opened on one side of a split is saved after it heals, with its old `ETag`, when both
    sides wrote the item at the same `seq`. The write is refused.

## Alternatives

- **Only the lab.** Real, but slow and not repeatable. A failure seen once in a hundred runs is nearly
  impossible to debug.
- **Only the simulator.** It would not exercise TLS, real sockets or the packaged binary.
- **An existing tool such as Jepsen or Toxiproxy.** Jepsen targets strongly consistent stores and
  brings a large toolchain. Toxiproxy sits between nodes and would need every link to go through it.
  Rules inside each container's namespace are enough here.
- **A library that fakes time for a whole container.** It works by intercepting system calls, which is
  unreliable with Go binaries that do not use the C library.
- **Formal modelling** of the election, handover and replay rules, for example in TLA+. Valuable, and
  it does not replace testing the code. It could be added for the handover in particular.

## Open questions

1. How strict should determinism be? Full determinism needs all node logic to be stepped by the
   scheduler, including database writes. A looser version, with virtual time but real goroutines, is
   much easier to build and catches most bugs, but a failing seed may not reproduce.
2. Is a lab-only control endpoint acceptable, given that it means the lab binary is not exactly the
   production binary?
3. Should the lab run on the homelab VM only, or also in CI?
4. Should the simulator be able to run two versions of the node code at once, for upgrade scenarios, or
   is that left to the lab?
5. How long should the nightly random exploration run?
