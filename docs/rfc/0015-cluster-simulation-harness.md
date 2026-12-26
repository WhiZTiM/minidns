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

The clustering design in [0005](0005-clustering-design.md) allows two primaries during a split and
relies on merging afterwards. Whether that is safe depends on behaviour under failures that are rare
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
   packet hash, primary and term.
4. **No silent loss.** After convergence, every write that was acknowledged is in use, or is a sibling
   in a conflict shown to the user, or is listed in a merge report.
5. **No resurrection.** A deleted item does not come back, unless an add-wins rule says it should.
6. **Revocations hold.** A user or token removed on either side of a split is removed after the merge.
7. **Membership limit.** No join or merge is accepted that would make more than eight members. If two
   sides of a split each added nodes and the total exceeds eight, membership changes other than
   removal are refused until it does not.
8. **Same blocking.** After convergence, every node gives the same answer for the same name and
   client.
9. **Refusals are clear.** Every refused write has an error code that matches the node's state.
10. **Bounded resources.** No queue or memory use grows without limit during a long fault.
11. **Order does not matter.** Two nodes that hold the same packets use the same values, whatever
    order they received them in.
12. **Always repairable.** Whenever at least one node is running with an intact database, some node
    is eligible to be primary.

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
2. Two nodes: split, a write on each side to a set, heal.
3. Two nodes: split, a write on each side to the same record, heal, resolve.
4. Three nodes in a line where the ends cannot reach each other: heartbeats passed on, requests
   relayed, and a primary that must collect a distant node's writes before it accepts more.
5. A one-way link between the primary and a standby.
6. The highest-weight node flaps every few seconds.
7. A standby is offline for a long time, with many changes and deletions meanwhile.
8. A removed node tries to return.
9. A node's clock jumps a year forwards, and another's a year backwards.
10. A node is killed in the middle of a sync, and in the middle of a multi-batch changeset.
11. Eight nodes with random partitions and healing for a simulated day.
12. A split leaves the cluster with more than eight members.
13. A changeset that breaks DNS on one node: safe mode and revert.
14. Mixed versions: a newer primary writes a packet type an older standby does not know.
15. A blocklist update during a split.
16. Two links between the sides of a split heal in the same second.
17. A node is restored from an old copy of its disk: one that had been primary, and one that never
    wrote anything.
18. A node restarts alone while every other member is down, and must become primary.
19. A restarted node's heartbeats are accepted at once by nodes that saw its earlier ones.
20. A deletion marker has been removed everywhere, and an old copy of the deleted item arrives late.
21. Two sides of a split each make a change that is valid alone and invalid together: one deletes a
    client group, the other uses it.
22. A change breaks DNS on the primary, and another change follows it within the probation period.
23. An internet outage follows an unrelated change: nothing is reverted and a primary remains.

## Alternatives

- **Only the lab.** Real, but slow and not repeatable. A failure seen once in a hundred runs is nearly
  impossible to debug.
- **Only the simulator.** It would not exercise TLS, real sockets or the packaged binary.
- **An existing tool such as Jepsen or Toxiproxy.** Jepsen targets strongly consistent stores and
  brings a large toolchain. Toxiproxy sits between nodes and would need every link to go through it.
  Rules inside each container's namespace are enough here.
- **A library that fakes time for a whole container.** It works by intercepting system calls, which is
  unreliable with Go binaries that do not use the C library.
- **Formal modelling** of the election and merge rules, for example in TLA+. Valuable, and it does not
  replace testing the code. It could be added for the merge rules in particular.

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
