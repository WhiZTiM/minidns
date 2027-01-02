# How the cluster gets built and reviewed

Status: in progress. Round 1 has started.

[Build the cluster](2027-01-02-002-cluster-implementation.md) says what is built and in which order.
This plan says who builds it, how each step is reviewed before the next one starts, and how the
simulator is kept out of the released binary.

## Who does what

- **A coordinator** holds the plan. It writes the brief for each step, runs the checks itself,
  carries findings between the others, merges, and stops for a person at the points named below.
  It writes no cluster code.
- **Two implementers** (Opus), each in a git worktree of its own, so that they never edit the same
  checkout.
  - **Data:** the store and journal, the snapshot, the stream and the copy, forks.
  - **Network:** identity and links, heartbeats, who is primary, handover, members.
- **One reviewer** (Fable), read only. It is kept for the whole build, so that it remembers the
  threat model and what it asked for in earlier steps. It never sees an implementer's reasoning,
  only the RFCs, the brief and the code.
- **A second reviewer with no history,** for the last pass of steps 5 and 8 only. A reviewer who has
  followed every round stops seeing what it has got used to.

Nobody but the coordinator commits. Implementers are given `AGENTS.md`, the code standards, the
ADRs, the RFC sections for their step, and the list of files they may touch.

## The loop for one step

```mermaid
flowchart TB
    brief["Coordinator: brief for the step"] --> note["Implementer: a short design note<br/>packages, interfaces, what is tested how"]
    note --> r0["Reviewer: threat model for this step,<br/>and whether the design can be tested"]
    r0 -- "changes asked for" --> note
    r0 -- "agreed" --> code["Implementer: code and tests"]
    code --> checks["Coordinator: gofmt, vet, tests with -race,<br/>both builds, fuzzing for a fixed time"]
    checks -- "fail" --> code
    checks -- "pass" --> r1["Reviewer: threat model, code, testability"]
    r1 -- "findings" --> fix["Implementer: fix, or answer why not"]
    fix --> checks
    r1 -- "no blocker or major left" --> merge["Coordinator: merge, run every earlier scenario"]
```

- **Review before code.** The design note is a page. Changing an interface there costs minutes, and
  after the code it costs a round.
- **Three questions in every review,** each answered separately:
  - **Threat model.** Can anything that arrives from a peer, a file or the API exceed a size, cause
    a panic, leak a secret into a log, or leave a file readable by others?
  - **Code.** Does it do what the RFC says, case by case? Does it follow the code standards? Is
    there a simpler form?
  - **Testability.** Can each rule be reached by a test without a real network, clock or disk? Is
    there a scenario for every row of the RFC's tables that this step builds?
- **Findings carry a severity:** blocker, major or minor. A step is done when no blocker or major
  is left. Minor ones go into a list in this file.
- **At most three rounds of findings for a step.** What the implementer and the reviewer still
  disagree on after that comes to a person, with both positions, and is not settled by the
  coordinator.
- **A finding that is really about the design** changes the RFC first, and needs a person.

## The threat model

The reviewer writes it before step 1, as `docs/dev-doc/CLUSTER_THREAT_MODEL.md`, and adds to it at
every step. It starts from this:

- **What is worth protecting:** that DNS keeps answering, the configuration, password hashes and
  session signing keys, the cluster key, and each node's private key.
- **Who is considered:**
  - someone on the home network who can reach the cluster port and the API, and has no key
  - a node that was removed and still knows the cluster key
  - a member that sends malformed or oversized messages, through a fault or a different version
  - someone who holds a discarded SD card, a backup or a database saved after a split
- **Who is not:** a member that lies on purpose. A member holds the whole configuration already.
  Its messages must still be bounded and must never crash a node.
- **What every step is checked against:** every size is limited before memory is allocated, no
  input causes a panic, every reader of outside input has a fuzz test, no secret is logged or
  returned, and every file that holds secrets has the permissions of the database.

## The simulator, and keeping it out of the release

The aim is that a scenario can cut links, stop clocks, lose the last write of a disk and kill a
node at a chosen line, and that none of this is in the binary that people install.

- **Seams that are always there.** The cluster code gets its clock, its network, its randomness and
  its disk sync through small interfaces, with the real ones as the defaults. This costs nothing at
  run time, and ordinary tests use it too.
- **Everything else behind a build tag,** `minidns_sim`.
  - The simulated network, clock and disk are a package that only builds with the tag.
  - Where a scenario has to reach inside a package, for example to stop a node between the commit
    of an entry and its send, the package has a pair of files. One is built without the tag, and
    its hook functions are empty, so the compiler removes the calls. The other is built with the
    tag, and its hooks call into the simulator.
  - Files of a package that exist only for the simulator, such as accessors to its internals, also
    carry the tag.
- **Two builds are tested every time:** `go test -race ./...` and
  `go test -race -tags minidns_sim ./...`.
- **A test proves the release is clean:** the packages that the normal build of `cmd/minidns`
  depends on must not include the simulator, and the built binary must hold none of its symbols.
- **Hooks are few and named.** Each one is listed in the simulator's documentation with the
  scenario that needs it. A hook that no scenario uses is removed.

The reviewer checks in every step that a new rule can be driven from a scenario, and that no
behaviour differs between the two builds except through a listed hook.

## Rounds

```mermaid
flowchart LR
    r1["Round 1<br/>Data: step 1"] --> r2["Round 2<br/>Data: step 2<br/>Network: steps 3 and 4"]
    r2 --> r3["Round 3<br/>Data: step 5<br/>Network: joins it"]
    r3 --> r4["Round 4<br/>Network: step 6"]
    r4 --> r5["Round 5<br/>Data: step 8<br/>Network: steps 7 and 9"]
    r5 --> r6["Round 6<br/>step 10, then a whole review"]
```

- **Round 1** is one implementer only, because everything else builds on the store.
- **Round 2** runs both at once: they touch different packages. The simulator's seams are agreed in
  the design notes of both before either writes code.
- **Round 3** is the first time two nodes share data. Both work on it, and the second reviewer reads
  it cold.
- **Rounds 4 and 5** are where states pile up. Every earlier scenario runs at each merge.
- **Round 6** ends with one review of the whole cluster against the RFCs and the threat model.

Step 11 of the build plan, the lab on real boards, is not part of this and needs hardware.

## Where it stops for a person

- **Before round 1:** the go-ahead, which was given on 2027-01-02.
- **After round 2:** the two benchmark numbers. If copying the index is slow on a small board, the
  design changes before more is built on it.
- **After round 3:** two nodes follow each other. A good moment to try it by hand.
- **After each of rounds 4, 5 and 6:** a short report of what was built, what the reviewer found,
  and what was left as minor.
- **At any time:** a disagreement that three rounds did not settle, a finding that changes an RFC,
  or a new dependency.

## Decided before starting

1. **No separate branch.** The work is committed on `main`, so that it can be followed there: one
   commit for each step once its review has passed, without trailers, and nothing pushed. The
   implementers still work in worktrees of their own, and the coordinator brings a reviewed step
   over.
2. **How far in one go.** Rounds 1 and 2, then the stop above. This is the coordinator's proposal,
   and it was not objected to.
3. **The existing `app/internal/cluster` package.** Step 4 replaces its transport and keeps what it
   does for retries and silent peers. Also the coordinator's proposal.

## Cost

Each round is several long agent runs: a design note, its review, the code, and up to three rounds
of findings, for one or two implementers. Six rounds are a large amount of work and of tokens. The
stops above are also the places to end early.

## Minor findings left open

None yet.
