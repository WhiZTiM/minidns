# 0014: Development, code design principles and testing

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

The code is written so that everything outside the process, namely time, the network, the file system
and randomness, sits behind a small interface that can be swapped. Production uses the real thing,
integration tests use the real thing on loopback, and simulations use controllable fakes. Tests run in
tiers, from unit tests that take seconds to a soak test on a VM in a homelab. This RFC also proposes
JSON, not Protocol Buffers, for messages between nodes, and no gRPC.

## Motivation

The hard bugs in this system will be in clustering: elections, splits, handovers and healing under failures and
odd timing. Those cannot be tested reliably with real clocks and real networks. The ability to fake
them has to be designed in from the first package, because adding it later means touching every call
to `time.Now`.

## Proposal

### Code design principles

- **Standard library first.** Each new dependency is justified in the change that adds it.
- **Small interfaces at the edges, concrete types inside.** An interface exists where something is
  swapped, and not otherwise.
- **Immutable snapshots on the query path.** Build, validate, swap.
- **Untrusted input is bounded.** DNS packets, blocklists and cluster messages have size limits and
  never cause a panic. Parsers are fuzzed.
- **No global state.** A node is a value built from its dependencies, so several nodes can run in one
  test process.
- **State machines are explicit.** Election, links and safe mode are written as states and events
  that can be driven step by step, with no goroutines hidden inside.
- **Errors say what to do.** Especially those that reach a user through the API.
- **Logs are structured**, through `log/slog`, and never contain secrets or query names above debug
  level.

### Swappable parts

| Interface | Production | Integration | Simulation |
| --- | --- | --- | --- |
| Clock: now, timers, tickers, sleep | System clock | System clock | Virtual clock that the test moves forwards or backwards |
| Transport: dial and listen between nodes | TLS over TCP | TLS over loopback | In-memory network that can drop, delay, reorder and partition |
| Upstream resolver | UDP, TCP, DoT, DoH | Fake upstream on loopback | Scripted answers and failures |
| File system and database location | Data directory | Temporary directory | Temporary directory or memory, with injectable errors |
| Randomness | Secure random source | Secure random source | Seeded, so a run can be repeated |
| List fetcher | HTTP client | Local HTTP server | Scripted content and failures |

```mermaid
flowchart TB
    subgraph node["Node logic: the same code in every run"]
        core["DNS engine, cluster state machines,<br/>configuration, health"]
    end
    core --> clock["Clock"]
    core --> tr["Transport"]
    core --> up["Upstream resolver"]
    core --> fs["File system"]
    core --> rnd["Randomness"]

    clock --> c1["System clock"]
    clock --> c2["Virtual clock"]
    tr --> t1["TLS over TCP"]
    tr --> t2["In-memory network<br/>with faults"]
    up --> u1["UDP, TCP, DoT, DoH"]
    up --> u2["Scripted answers"]
    fs --> f1["Data directory"]
    fs --> f2["Temporary directory<br/>with injected errors"]
    rnd --> r1["Secure source"]
    rnd --> r2["Seeded source"]
```

In each pair, the first is used in production and integration tests and the second in simulation.

Rules that keep this honest:

- No package other than the clock's calls `time.Now`, `time.Sleep`, `time.After` or creates a timer. A
  check in CI enforces it.
- No package other than the transport's opens a socket to another node.
- The wiring that chooses implementations lives in one place, `main` for production and a helper for
  tests. There are no build tags that change behaviour, except the control hook described in
  [0015](0015-cluster-simulation-harness.md).

Go's `testing/synctest` package can also provide fake time for tests of single components. The clock
interface is still needed, because the simulator must set a different time on each node and move time
backwards, which a single shared fake clock cannot do.

### Test tiers

| Tier | What | Runs | Time |
| --- | --- | --- | --- |
| Unit | One package, fakes for everything outside it. Includes fuzz seeds and table tests | Every change, `go test -short ./...` | Seconds |
| Quick | A whole node in one process with a fake upstream and a temporary directory, driven through the API and DNS on loopback high ports | Every change, `go test -race ./...` | Under a minute |
| Simulation | Several nodes in one process with virtual time and network, many seeded scenarios | Every change for a small set, nightly for a large set | Minutes |
| Cluster lab | Real binaries in containers with real sockets and injected faults | Before a release and on changes to clustering | Tens of minutes |
| Homelab soak | A cluster on VMs and a real Raspberry Pi, real blocklists, replayed query load, for days | Before a release | Days |
| Benchmarks | The compute goals in [0002](0002-product-requirements.md), on the reference machine | Before a release, tracked over time | |

```mermaid
flowchart LR
    u["Unit<br/>seconds<br/>every change"] --> q["Quick<br/>under a minute<br/>every change"]
    q --> s["Simulation<br/>minutes<br/>every change and nightly"]
    s --> l["Cluster lab<br/>tens of minutes<br/>before release"]
    l --> h["Homelab soak<br/>days<br/>before release"]
    h -. "a bug found here gets a test<br/>in the lowest tier that reproduces it" .-> u
```

- Tests never depend on public DNS or internet access, and never need a privileged port such as 53.
- A failure in the simulation or lab tiers prints the seed and the scenario, so it can be replayed.
- A bug found in a higher tier gets a test in the lowest tier that can reproduce it.

Tiers three and four are described in [0015](0015-cluster-simulation-harness.md).

### The homelab soak

- Three or more VMs and one Raspberry Pi 3, on an isolated network segment.
- The build under test, real blocklists of about two million names, and a load generator replaying a
  synthetic query mix. Real query logs from a home network are never used or stored.
- A schedule of faults: node restarts, link drops, clock steps, a full disk.
- Pass criteria are the invariants in 0015 together with the compute goals: no failed DNS answers
  beyond those caused directly by a fault, memory within budget throughout, and convergence after
  every fault.

How this lab is built belongs in `docs/dev-doc/` once it exists, written so that anyone can reproduce
it without details of a particular home network.

### Wire format between nodes: JSON or Protocol Buffers

gRPC is not used in either case. Messages are length-prefixed frames on one TLS connection, as in
[0005](0005-clustering-design.md). The question is only how a frame's body is encoded.

| | JSON | Protocol Buffers |
| --- | --- | --- |
| Dependency | None, `encoding/json` | `google.golang.org/protobuf`, plus generated code and a generator in the build |
| Binary size | No change | Larger. Not measured |
| Size on the wire | Larger. Compresses well | Smaller |
| Speed | Slower. Irrelevant at a few messages per second | Faster |
| Schema | Go structs and tests | `.proto` files, checked by the generator |
| Compatibility | Unknown fields ignored by convention | Unknown fields kept by design |
| Debugging | Readable in a log or packet capture | Needs a decoder |
| Items | Values are already JSON for the API | Values would be converted or wrapped |

**Proposal: JSON** for all control messages and journal entries, and **raw binary frames** for bulk
content such as blocklist chunks and copies of the database.

- Traffic is light: heartbeats every two seconds and occasional small journal entries. Encoding cost
  cannot matter.
- Item values are JSON in the database and in the API. Sending them as they are avoids a second
  schema for the same data.
- Being able to read a captured exchange is worth a great deal while the protocol is young.
- The one bulky thing, blocklist content, is not encoded in either format.

Each frame has a one-byte type, so a different encoding can be introduced later for a new protocol
version without changing the framing.

This becomes an ADR when accepted.

## Alternatives

- **Test clustering only with real processes and sleeps.** Slow, and flaky in exactly the cases that
  matter.
- **A general fault-injection library.** Our own interfaces are a few dozen lines each and add no
  dependency.
- **`testing/synctest` alone** for fake time. See above.
- **Protocol Buffers with a hand-written encoder.** It avoids the dependency but not the second
  schema, and we would own the encoder.

## Open questions

1. Which Go version is the minimum? `testing/synctest` and some standard library cryptography need a
   recent one.
2. Where does CI run, and can it run the cluster lab, which needs containers with network
   administration rights?
3. Should a known-good protocol exchange be stored as test data, so that an incompatible change to a
   message fails a test?
4. Is a Raspberry Pi 3 available for the soak and benchmarks, or should a constrained VM stand in for
   it at first?
5. Should the choice of JSON be revisited once the size of a full sync of a large configuration has
   been measured?
