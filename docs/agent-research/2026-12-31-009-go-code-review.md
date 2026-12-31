# Review of the Go code

- Date: 2026-12-31
- Related: [plan to fix what this review found](../agent-plans/2026-12-31-006-go-code-quality.md),
  [ADR 0003](../adr/0003-sqlite-for-storage.md), [RFC 0002](../rfc/0002-product-requirements.md),
  [RFC 0014](../rfc/0014-development-and-testing.md), [code standards](../dev-doc/CODE_STANDARDS.md)

## Scope

The Go module in `app/` (`cmd/`, `internal/`, `pkg/`) at commit `15811c0`, read from a clean copy made
with `git archive`, so that uncommitted work of others was not seen. `app/internal/db`, added in
`a023776` with `app/sql-schema.sql` as its specification, got the closest look. The web UI was not
reviewed.

Three commits landed while this review was being written: `c2cff21`, `d854e6e` and `fe73cdb`. They add
`app/api/` (about 3,000 lines), move `app/internal/router` to `app/router`, and change
`app/cmd/minidns/serve.go` and the `Makefile`. **None of that is reviewed here.** Line numbers below are
those of `15811c0`. The files named in the findings were not changed by the later commits, except
`serve.go` and the router.

One fact shapes the priorities. At `15811c0` the command `minidns serve` uses only `dnsserver`,
`resolver`, `ratelimiter`, `server`, `router` and `cluster`. Nothing calls `blocklist`, `db`, `pkg/alg` or
`pkg/hashing` outside their tests (`deadcode` lists all of them as unreachable from `main`). So a fault in
the DNS path can take a home network down today, and a fault in `db` or `blocklist` can only do so once
they are connected.

## How it was reviewed

All code and tests were read. The following was run in the clean copy, on macOS 27.3 (Apple M4 Pro) with
Go 1.27.5, unless a container is named.

| Command | Version | Result |
| --- | --- | --- |
| `gofmt -l .` | Go 1.27.5 | Lists `internal/blocklist/blocklist.go`. Exits with 0 all the same |
| `go vet ./...`, also with `GOOS=linux GOARCH=arm GOARM=7` and `GOARCH=arm64` | | Clean |
| `go test -race -count=1 -cover ./...` | | All pass. Coverage is in [Tests](#tests) |
| `go test -race -count=3 -shuffle=on ./...` | | All pass |
| The test binaries built for `linux/arm` (`GOARM=7`) and `linux/arm64`, run in `alpine:3` containers | Docker 29.10.2, emulated on Apple silicon | All 11 packages pass on both |
| `go run honnef.co/go/tools/cmd/staticcheck@latest ./...` | 2026.2.2 (v0.8.2) | 6 reports, all in `blocklistdb.go` |
| `golangci-lint run ./...`, with its default linters and with two wider sets | 2.16.0 | See the [plan](../agent-plans/2026-12-31-006-go-code-quality.md#3-a-small-set-of-linters) |
| `govulncheck -show verbose ./...` | v1.11.0, database of 2026-12-16 | No vulnerable code is called. Two advisories for a module, see [Dependencies](#dependencies) |
| `go run golang.org/x/tools/cmd/deadcode@latest ./...`, and with `-test` | x/tools v0.54.0 | See above. With `-test`: only `CompileAllowlist` |
| `go fix -diff ./...` | | Suggests nothing |
| `go test ./internal/blocklist -run '^$' -fuzz FuzzListParser -fuzztime 20s` | | 2.4 million inputs, no failure |
| `go test -run '^$' -bench . -benchmem -benchtime 1x ./internal/blocklist ./pkg/alg` | | Run once, to see that they work |
| `go build -trimpath -ldflags="-s -w"` for `linux/arm64` and `linux/arm` v7, twice each | | 9,109,664 B and 9,633,952 B. Both builds of a target are identical |
| `go mod verify`, `go mod tidy -diff`, `go list -m -u all` | | Verified, tidy. Updates are in [Dependencies](#dependencies) |

Experiments were written as extra test files in the copy only. They are described with each finding:

- damaged, truncated and partly overwritten database files given to `db.Open`;
- a full disk: `db.Open` and writes on a 3 MiB `tmpfs` in a `linux/arm64` container;
- 28 small changes that break `internal/db` on purpose, to see which test notices each;
- 15 changes to a schema, to see which the schema comparison notices;
- 20,000 compiled blocklist files with a few bytes changed and the checksums made right again, and one
  file crafted by hand;
- 3,000 queries to the DNS service while its upstream stays silent.

Not done: anything on a real Raspberry Pi or SD card, a power cut, a full disk on ext4, a second process
racing the first in earnest, long fuzzing, a run on Windows, and the DoT path against a real server. No
part of the project was sent to an outside service. Go tools and one container image were downloaded.

In the findings, **verified** means that it was run or reproduced, **read** means that it follows from
the code and was not run, and **suspected** means that it needs a run to be sure.

## Verdict

The code is in better shape than most at this stage. It is small, direct, uses current Go well, bounds
most untrusted input, and its tests are honest: they check behaviour and not implementation. The new
`db` package is careful. It survived the full-disk and damaged-file experiments without losing or
damaging data, and 20 of 27 deliberate breakages were caught by its tests.

Three things must be fixed. One is live: the DNS service has no limit on queries that wait for an
upstream, so a device on the network can exhaust memory when the internet is slow or down. One is
waiting: a compiled blocklist file with a crafted index makes a lookup panic on 32-bit ARM. One is
trivial: a file is not formatted. Beyond that, `db` cannot heal a `local.db` that is damaged deeper than
its first pages, and nothing enforces the rules for migration files.

The larger gap is automation. There is no CI, no lint configuration, no check of binary size, no build
for the ARM targets, one fuzz test and no benchmark of the query path. The `gofmt` failure at `HEAD` is
the proof that rules written in `AGENTS.md` are not enough by themselves.

## Findings

Severity: **must fix** before the code is relied on, **should fix**, or **nice to have**. `db` comes
first, as asked. The must-fix findings are M1 to M3, in [the DNS path](#the-dns-path-in-use-today),
[blocklist](#blocklist-not-connected-yet) and [the rest](#the-rest).

### `internal/db`

No must-fix finding.

#### D1. Damage beyond the first pages of `local.db` is not found, and never repaired. Should fix

- **Where:** `internal/db/database.go:261-273` (`checkConnections`), `internal/db/db.go:74-90`
  (`openDisposableDatabase`), `internal/db/database.go:290-297` (`isDamage`).
- **What:** `Open` reads only the schema version and the journal mode. SQLite reports damage only in
  pages that it reads. A `local.db` with damaged table pages opens without a warning. Each later query
  that touches those pages fails with `SQLITE_CORRUPT`. Nothing reacts to that error, and the next start
  opens the file "successfully" again.
- **How it goes wrong:** an SD card returns a bad block in the middle of `local.db`. Statistics and the
  query log stop working. Restarting does not help. The person has to know to delete `local.db` by hand,
  which is the repair that `Open` promises to do for them.
- **Verified:** a `local.db` of 565 KB with 16 KB zeroed at offset 32 KB, and one with its second half
  overwritten, both opened with no error and no log line. `PRAGMA integrity_check` on the open database
  listed the damaged pages, and `SELECT count(*), sum(length(node)) FROM cluster_peer` failed with
  "database disk image is malformed". A file cut at a page boundary was found and replaced, as the
  existing tests expect. A `config.db` with the same zeroed range also opened without error. ADR 0003 accepts that
  for the start ("a full check would read the whole file"), so this finding is about `local.db`, where a
  repair exists and is not reached.
- **Fix:** export a way to recognise damage (`db.IsDamaged(err)`), and let the code that reads and writes
  `local.db` report it to `Databases`, which records it (a marker file beside the database is enough) so
  that the next `Open` moves the file aside. Consider `PRAGMA quick_check` on `local.db` at start, in the
  background after DNS answers, and measure it on an SD card first.

#### D2. A migration that contains `COMMIT` is not atomic, and nothing checks the rules. Should fix

- **Where:** `internal/db/migrations.go:87-106` (`applyMigration`), `app/README.md` ("The migration
  itself must not set it, nor begin or commit a transaction").
- **What:** the rule exists only in the README. The file is run as given. A `COMMIT` in it ends the
  transaction that makes the migration all-or-nothing.
- **How it goes wrong:** a migration is `CREATE TABLE extra (...); COMMIT; INSERT INTO missing ...`. It
  fails at the `INSERT`. **Verified:** the database then has the table `extra` and still the old version.
  **Read:** every later start runs the migration again, fails at `CREATE TABLE extra` because the table
  exists, and `config.db` cannot be opened without repair by hand. minidns does not start.
- **Fix:** a test over the embedded migrations that fails on `BEGIN`, `COMMIT`, `END`, `ROLLBACK`,
  `SAVEPOINT`, `VACUUM`, `ATTACH` and `PRAGMA user_version` or `PRAGMA foreign_keys` as statements (the
  `BEGIN ... END` of a trigger is not one). The tokenizer in `schema_test.go` can be reused. It runs with `go test ./internal/db`, which the README
  already asks for.

#### D3. Any failure of `local.db` other than damage stops `Open`. Should fix, needs a decision

- **Where:** `internal/db/db.go:53-62`, and the comment at `db.go:34-36`: "DNS must not stay down for the
  sake of statistics".
- **What:** only `ErrDamaged` leads to a new `local.db`. A `local.db` from a newer minidns
  (`ErrNewerVersion`), a permission error or an I/O error make `Open` fail as a whole.
- **How it goes wrong:** someone upgrades, sees a problem and goes back to the previous version. If the
  upgrade migrated `local.db`, the old version refuses to start because of a file that holds only
  statistics. Once `serve` opens the databases before it listens, DNS is down for that. The existing
  test `TestOpenRefusesNewerDatabase` shows that this is intended for both files, so it is a decision
  rather than a bug: see the questions in the plan.
- **Verified** by that test and by reading. A full disk was better than expected. On a full 3 MiB
  `tmpfs`: a first start failed cleanly with "database or disk is full" and left no file behind, writes
  failed with the same error, reads kept working, `Close` worked, and `Open` of the existing databases
  succeeded while the disk was still full. That was `tmpfs`, not ext4 on an SD card.
- **Fix:** decide what `serve` does when only `local.db` cannot be opened. The simplest rule that keeps
  the promise is: a newer `local.db` is moved aside like a damaged one, and for other errors `serve`
  starts DNS without statistics and says so loudly.

#### D4. Seven behaviours of the package are not pinned by any test. Should fix

28 deliberate breakages were tried, one at a time (one did not compile). 20 made a test fail. These 7 did
not:

| Breakage that no test noticed | Where | Worth a test? |
| --- | --- | --- |
| The version is not read again inside the migration transaction | `migrations.go:89-95` | Yes. It is the guard for two processes that migrate at once. Two pools on one file can test it |
| `config.Close()` is not called when `local.db` fails to open | `db.go:61` | Yes, cheap: open a second time and check that nothing is locked, or count open files |
| `cache_size` is SQLite's default and not 1 MiB | `database.go:37` | Yes, one line in `TestPragmasOfEveryConnection`. It is part of the memory budget of RFC 0002 |
| Read connections are never closed when idle | `database.go:250` | Yes, with `testing/synctest` or by reading `DB.Stats()` |
| The journal mode is not checked after connecting | `database.go:264-270` | Hard: needs a file system without WAL. Leave, with the reason in a comment |
| The directory is not synced after the rename | `database.go:191` | Hard without injected faults. Leave |
| The write pool closes before the read pool | `database.go:97-101` | The comment says the order matters. The test that checks for leftover `-wal` files passes either way, so either the comment or the test is wrong. Find out which |

The tests that exist are good. In particular `TestWriteTxRollsBack` covers commit, error, panic and a
cancelled context, and checks afterwards that the only write connection still works, so a missing
rollback shows as a hang and not as a pass.

#### D5. The schema comparison has two blind spots. Nice to have

- **Where:** `internal/db/schema_test.go:98-150` (`describeSchema`).
- **Verified:** of 15 changes to a schema, it noticed 9 that matter (a foreign key's `ON UPDATE`, its
  target column, `WITHOUT ROWID`, a descending index, a trigger, a view, a default of another type, a
  new `UNIQUE`, `NOT NULL` on a primary key). It did not notice:
  - **rows that a migration inserts.** If migration `0002` adds default settings with `INSERT` and
    `sql-schema.sql` does not, or the reverse, the test passes;
  - **the order of columns**, which is deliberate and documented. It matters only for `INSERT` without
    column names and `SELECT *`. The review checklist in the plan forbids both in SQL;
  - the name of a constraint, a constraint written twice, and `PRAGMA application_id`. All harmless.
- The guard that refuses clauses it cannot compare (`collate`, `generated` and others) is a good idea
  and should stay. No migration inserts rows today, so nothing is hidden at `15811c0`.
- **Fix:** when the first migration inserts rows, compare the content of the tables that have rows in
  both databases. Until then, a line in the README's steps is enough.

#### D6. Two processes can use one data directory. Nice to have

- **Where:** `internal/db/database.go:158-192` (`createDatabaseFile`), and the comment at
  `database.go:32-34` that expects "a second minidns".
- **Verified:** four `Open` calls at once on an empty directory, 40 times: exactly one succeeded each
  time, and the other 120 failed with `open config.db.new: file exists`. No file was damaged and nothing
  was left behind. That error does not tell a person what happened.
- **Read:** `createDatabaseFile` removes a leftover `config.db.new` before it creates its own
  (`database.go:166-171`). If the "leftover" belongs to a process that is still writing it, that process
  later renames the other one's unfinished file into place. The window is small, and it was not hit in
  the 40 runs.
- **Fix:** when `serve` gets a data directory, take an exclusive lock on a lock file in it
  (`syscall.Flock`, Linux and macOS) and fail with "another minidns uses this directory".

#### D7. Smaller points in `db`. Nice to have

- `db.go:88`: `Open` panics on a nil logger, but only on the path where `local.db` is damaged. Use
  `slog.New(slog.DiscardHandler)` for nil, as the services do, or say that it must not be nil.
- There is no `journal_size_limit`. After one large transaction, or one long read during writes, the
  `-wal` file keeps its largest size until the last connection closes. On a small card, set a limit.
- `database.go:76-78`: `ReadPool` hands out the `*sql.DB`. A caller can close it or run
  `PRAGMA query_only = 0`. Fine while the callers are few. Reconsider when stores exist.
- An existing `config.db` is migrated without a copy. ADR 0003 names this. It becomes urgent with the
  second migration, not before.
- `database.go:195-201`: `syncDirectory` opens a directory and calls `Sync`. That fails on Windows. The
  package compiles for Windows, and RFC 0002 names only Linux targets, so this is only a note.

### The DNS path, in use today

#### M1. Nothing limits the queries that wait for an upstream. Must fix

- **Where:** `internal/dnsserver/dnsservice.go:152-193` (`answerQuery`),
  `internal/resolver/resolver.go:124-146` (`Forward`), `internal/dnsserver/localnetworks.go:28`,
  `internal/ratelimiter/clientratelimiter.go:38-46`.
- **What:** the DNS library starts a goroutine for each packet. `answerQuery` forwards each accepted
  query on a new UDP socket and waits up to 2 attempts of 2 seconds. The only limit is per client: a
  burst of 1,000, then 100 per second. Every loopback, private and link-local source address counts as a
  local client of its own, the source of a UDP packet can be forged, and there is no limit over all
  clients.
- **How it goes wrong:** the internet connection is down or slow, which is exactly when every device
  repeats its queries. Each waiting query holds a goroutine, a socket and buffers for 4 seconds. One
  device may hold 1,400 of them. A faulty or hostile device that varies its source address may hold any
  number. In a container with a small memory limit, minidns is killed, and then nothing on the network
  resolves, also after the internet is back, until something restarts it.
- **Verified:** with an upstream that never answers and the per-client limit raised to stand in for many
  clients, 3,000 queries gave 3,006 goroutines and 3,010 open files, and heap and stacks in use grew from
  1.8 MiB to 44 MiB (memory taken from the system from 13 MiB to 60 MiB). That is about 14 KiB and one
  socket for each waiting query. All of it was released after the timeouts.
- **Read:** when the process runs out of file descriptors, the library's TCP accept loop retries at once
  without a pause (`listenTCP` in `server.go` of `codeberg.org/miekg/dns` v0.6.158), which uses a whole
  core.
- **Fix:** a fixed number of forwards in progress for the whole service (a buffered channel as a
  semaphore, a few hundred). A query over the limit is answered with `SERVFAIL` at once, and counted in
  a metric. Queries for the same question that are already in progress can share one forward. Over the
  rate limit, drop UDP queries instead of answering `REFUSED`, so that minidns does not reflect packets
  at a forged address.

#### N1. A panic while answering a query ends the process. Should fix

- **Where:** `internal/dnsserver/dnsservice.go:152`.
- **What:** the library does not recover from a panic in a handler (**read**: there is no `recover` in
  v0.6.158). Any panic in `answerQuery`, in the resolver or later in the blocklist lookup ends minidns.
- **How it goes wrong:** M2 below is one way to get such a panic. One bad query or one bad file then
  takes DNS down for the whole network, where it would otherwise fail one answer.
- **Fix:** `defer` a `recover` in `answerQuery` that logs the panic with its stack, counts it in a
  metric and answers `SERVFAIL`. This does not replace fixing the cause. A test with a provider that
  panics proves it.

#### N2. The DNS service has no test with malformed or hostile packets. Should fix

- **Where:** `internal/dnsserver/dnsservice_test.go`.
- **What:** the tests cover local and remote clients, rate limits, truncation and upstream failures, but
  no packet that is cut short, has no question, has two, is a response, or has an unknown opcode.
  **Read:** the library refuses these before the handler runs (`DefaultMsgAcceptFunc`), so the behaviour
  is right today. But it rests on a library that is at v0.6 and changes often, and
  `dnsservice.go:171-174` (the `FORMERR` branch) is not covered.
- **Fix:** a table test with raw packets, and a fuzz test that sends arbitrary bytes over UDP and TCP to
  a service with a fake upstream, and requires that the service still answers a good query afterwards.

#### N3. Smaller points on the DNS path. Nice to have

- `internal/resolver/resolver.go:151-152`: each attempt formats two metric names with `fmt.Sprintf` and
  looks both up in a locked map. **Suspected** to be measurable at 2,000 queries per second on a Pi.
  Keep the two counters of each server in a small map built when the provider is set. Measure with the
  benchmark that the plan adds before changing it.
- `internal/resolver/dot.go:28-37`: DoT makes a new TLS connection for every query. Only `minidns lookup
  --dot` uses it today. It needs connection reuse before `serve` forwards over DoT.
- `internal/resolver/resolver.go:84-119`: `Lookup` has no timeout of its own, unlike `Forward`. The
  `lookup` command passes a context without a deadline, so it relies on the library's defaults.
- `internal/dnsserver/dnsservice.go:124-149`: `Run` waits for `<-started` without watching `ctx`. With
  the library's defaults the server always starts, so this cannot hang today.
- `cmd/minidns/serve.go:89-93`: when the second `Listen` fails, the first listener stays open until the
  process exits, which is at once. Harmless, and worth a `defer` when `serve` grows.

### `blocklist`, not connected yet

#### M2. A crafted bucket index makes a lookup panic on 32-bit ARM, and reserve 4 GiB elsewhere. Must fix before the lookup is used

- **Where:** `internal/blocklist/blocklistdb.go:521-529` (the size check in `parseBucketIndex`),
  `internal/blocklist/lookup.go:93-97` (`readBucket`), `internal/blocklist/blocklistdb.go:551-556`
  (`resizeBuffer`).
- **What:** the check of each bucket computes `start+bdbEntrySize+bdbChecksumSize` and `end-start` in
  `uint32`, which wraps around. An index can therefore say that one bucket is nearly 4 GiB long, and
  then step back to a small offset with one bucket that "ends before it starts", and still pass every
  check. The check that the file is long enough looks only at the last entry of the index.
  `readBucket` then converts the size to `int`.
- **How it goes wrong:** on `linux/arm` the size becomes negative and `resizeBuffer` slices with it. The
  goroutine panics, and with N1 the process ends: DNS is down, and stays down at every restart while
  that file is in place. On 64-bit, the lookup asks for a 4 GiB buffer, fails with `EOF`, and puts the
  buffer in a pool.
- **Verified:** a file of 263,290 bytes made from a valid one by changing the index and setting both
  checksums right. On `linux/arm` v7 in a container: `panic: runtime error: slice bounds out of range
  [:-263280]` in `resizeBuffer`, called from `lookup`. On `darwin/arm64`: the lookup returned an error
  and the memory taken from the system grew by 4,101 MiB. 20,000 files with random changes and corrected
  checksums did not find it: none panicked on either platform. It takes a deliberate file, or a compiler
  bug.
- **How likely:** the file is written by the same node that reads it
  ([ADR 0002](../adr/0002-nodes-sync-blocklists-and-compile-their-own.md)), and random damage does not
  pass the checksums. So this needs someone who can write to the data directory, or a future bug in the
  writer. It is "must fix" because `AGENTS.md` rules out a panic on malformed data without exception,
  and because the fix is small.
- **Fix:** in `parseBucketIndex`, require `start <= end` for every bucket, compare sizes in `int64`,
  and require that the last offset is the size of the file (pass the size to `newBdbReader`). Refuse a
  bucket larger than a fixed limit. In `parseBodyUniqueSetList`, refuse more than `bdbMaxSets` sets:
  the limit is 1,000,000 today (`blocklistdb.go:456`), which lets a file ask for 24 MB of slice headers
  where the writer can never produce more than 32,768 sets. Add the crafted file as a test, and a fuzz
  test that corrects the checksums before it opens the file.

#### B1. Temporary files left by a crash are never removed. Should fix when the package is connected

- **Where:** `internal/blocklist/downloader.go:114`, `internal/blocklist/compiler.go:168`,
  `internal/blocklist/record_sorter.go:95`. All create `.blocklist-*.tmp` in the data directory.
- **What:** each is removed when its function returns. After a power cut or a kill in the middle,
  nothing removes it. **Read:** there is no code that looks for these files.
- **How it goes wrong:** a download can be 128 MiB, and the sorter's file 10 bytes for each name. A Pi
  that loses power during a few nightly updates fills its card with files that nobody knows about. Then
  updates fail, and `config.db` cannot be written.
- **Fix:** one function that removes `.blocklist-*.tmp` in a directory, called once before the first
  download or compile. The process holds the lock of D6 by then, so no other process owns them.

#### B2. Smaller points in `blocklist`. Nice to have

- `blocklist.go` is an empty exported type and the file that fails `gofmt` (M3). Delete it.
- `blocklistdb.go:1-4`: the package comment is followed by a blank line, so Go does not treat it as the
  package's documentation, and it says "This is WIP".
- `blocklistdb.go:186-256`: `bdbHeader.magic`, `bdbHeader.version` and two fields of `bdbBodyRaw` are
  never used (`staticcheck` U1000). `bdbBodyRaw` can be two local variables.
- `blocklistdb.go:316-373`: comments that number the steps ("03. extract entryCount") repeat the code.
  The file's long description of the format, on the other hand, is excellent and should stay.
- `blocklistdb.go:442`, `495`: `for i, _ := range`. `list_parser.go:53`: `err == bufio.ErrBufferFull`
  where `errors.Is` is the habit elsewhere.
- `downloader.go:91-154` writes a temporary file and renames it by hand, and `compiler.go:167-189` has
  `replaceFile` for the same job. Use `replaceFile` in both. Neither syncs the directory after the
  rename, which `db` does. Here the worst case after a power cut is the old file, which is fine, but say
  so in a comment.
- `CompileAllowlist` has no test (`deadcode -test`).

### The rest

#### M3. `internal/blocklist/blocklist.go` is not formatted. Must fix, trivial

`gofmt -l .` lists it at `15811c0`. `AGENTS.md` requires a clean `gofmt` before a Go change is finished.
The file is three lines of dead code (B2), so deleting it is the fix. It is listed as "must" because it
shows that the rule is not checked by anything.

#### R1. `ratelimiter` carries code that nothing uses, with a flaw in it. Nice to have

- `internal/ratelimiter/tokenbucket.go` and the `RateLimiter` interface (`ratelimiter.go:14-17`) are
  used only by their own tests. **Read:** `tokenbucket.go:59` adds the refill in `float32`. With a large
  bucket that is nearly full, a small refill is lost to rounding while `lastRefill` still moves on, so
  frequent calls refill more slowly than configured. It also returns a plain error, not
  `ErrRateLimitExceeded`, when the clock goes backwards. Delete the type until something needs it.
- `gcra.go:23`: a rate above 1,000,000,000 per second makes `interval` zero, and the limiter then
  allows everything. `checkLimit` should refuse it.
- `clientratelimiter.go:40-46`: `DefaultClientRateLimiter` repeats the constructor. Call
  `NewClientRateLimiter(100, 1000)` and keep one place that builds the struct.
- Every method takes the clock as an argument (`ConsumeOne(client, clock)`). A clock given once, to the
  constructor, is simpler to use and cannot be mixed up between calls.

#### C1. `cluster`: a repeated message is answered with nothing. Nice to have

- **Where:** `internal/cluster/postoffice.go:125-127`, `internal/cluster/cluster.go:211-215`.
- **Read:** a message whose ID was seen before gets no reply. `connection.go:66` sets `Idempotency-Key`
  so that Go's HTTP client may send a request again after a dead connection. If the first copy did
  arrive, the answer to the second is empty, `recordHeartbeat` fails to decode it, and one heartbeat
  counts as failed although the peer is fine. One failure does not mark a peer unreachable, so the
  effect is a debug log line. It will matter for messages with real replies: remember the reply with the
  ID, or reply with a status that says "already handled".
- The package is otherwise careful with what a peer sends: sizes are bounded, the sender is taken from
  the certificate and not from the message, and relayed messages are refused.

#### S1. Structure, names and comments. Nice to have, as one batch

- **`internal/utl`** is the generic name that the code standards warn against, has no comments, and
  holds only a clock. Call it `clock`. Also decide how time is faked (see the questions in the plan):
  `dnsserver` and `ratelimiter` take a `utl.Clock`, while `cluster`, `blocklist`, `server` and one line
  of `dnsserver` use the `time` package directly (9 places in 5 files), and `cluster`'s tests use
  `testing/synctest`. RFC 0014, still a draft, wants no direct calls at all.
- **`pkg/alg`** (`MapOrVec`) is used by nothing, and `pkg/hashing` only by `blocklist`. `app/README.md`
  says that everything except `cmd/` lives in `internal/`. Move `hashing` to `internal/`, and delete
  `alg` or move it with the code that will use it.
- **Names that repeat the package:** `cluster.ClusterService`, `dnsserver.DNSService`,
  `router.NewRouter`, `ratelimiter.GCRARateLimiter`. Go's habit is `cluster.Service`. This is taste, and
  the project may prefer the explicit names. Decide once.
- **`resolver.DnsExchangePolicy`** should be `DNSExchangePolicy`. `resolver.UpstreamResolver` is one
  server and `resolver.Upstream` is the resolver that uses it, which reads the wrong way round:
  `Server` and `Upstream` would say it.
- **`seenMessages.isRepeated`** (`envelope.go:78`) is named as a question, as the standards ask, but it
  also remembers the message. `markSeen`, returning whether it was new, would not surprise a reader.
- **Missing comments on exported names:** `BlockRule` and its values, the `NodeState` values, the
  `Protocol` values, `ErrRateLimitExceeded`, `RateLimiter`, `Clock`, and package comments for
  `ratelimiter`, `utl`, `alg` and `hashing`.
- **Three services** (`HTTPService`, `DNSService`, `ClusterService`) each have `Listen`, `Run`,
  `WithLogger` and the same shutdown shape. That is fine: they are short and differ in detail. Do not
  build a framework for them.

### What a linter would and would not have found

It is worth being exact, because the plan proposes linters. `staticcheck` found the unused fields and
the `for i, _` loops. `revive` found the missing comments and names. **No linter found M1, M2, D1 or
D2.** `gosec` reported 54 problems, none of them real, and did not report the conversion at
`lookup.go:97` that M2 is about, because on the machine that runs it the conversion cannot overflow.
M2 was found by reading and proved by running the tests' platform as `linux/arm`. D4 was found by
breaking the code on purpose.

## Tests

| Package | Coverage | Notes |
| --- | --- | --- |
| `cmd/minidns` | 86.5% | No test starts `serve` and sends it a DNS query. `TestServeErrors` needs port 8778 to be taken, and takes it itself if it is free |
| `internal/blocklist` | 90.3% | The only fuzz test, two benchmarks. The slowest package: 12 s with `-race` when the machine is busy |
| `internal/cluster` | 91.6% | Uses `testing/synctest` for the silence timer. `TestNodesFindEachOther` waits on real time: 2.3 s |
| `internal/db` | 86.4% | See D4 and D5 |
| `internal/dnsserver` | 91.5% | See N2 |
| `internal/ratelimiter` | 91.0% | |
| `internal/resolver` | 97.0% | |
| `internal/router` | 100% | |
| `internal/server` | 84.5% | Starts 100 servers to catch an ordering bug, which is a good test of a race |
| `internal/utl` | 0% | No tests, four lines of code |
| `pkg/alg`, `pkg/hashing` | 100% | SipHash is checked against the published vectors |

- All tests use loopback addresses and free ports. None needs the internet, public DNS or a privileged
  port. The public resolvers appear only as constants that a test compares.
- Three runs in random order with the race detector passed. No flaky test was seen. The tests that wait
  on real time (`cluster`, `downloader`) use generous limits.
- Missing kinds of test: a whole node in one process (the "Quick" tier of RFC 0014), fuzz tests for the
  compiled blocklist file, DNS packets and cluster envelopes, a benchmark of the query path, and any
  test on 32-bit.

## Dependencies

At `15811c0` the binary contains 9 modules. `go.mod` requires 5 directly, `go list -m all` names 71, and
`go.sum` has 72 lines.

| Direct dependency | Used for | Earns its place? |
| --- | --- | --- |
| `codeberg.org/miekg/dns` v0.6.158 | DNS messages, server and client | Yes: writing a DNS parser is the larger risk. But it is before 1.0, has no `recover` around handlers and retries failed accepts without a pause (M1, N1). Pin it, read its changes at each update, and keep tests at its edges (N2). See [DNS library and storage](2026-12-26-001-dns-library-and-storage.md) |
| `github.com/VictoriaMetrics/metrics` v1.45.1 | `/metrics` | Yes. Small, and the standard library has no counterpart |
| `github.com/spf13/cobra` v1.10.2 | Two commands and eleven flags | Arguable. The standard `flag` package can do this in about 60 lines. See [dependency binary size](2026-12-29-002-dependency-binary-size.md) for what it costs |
| `golang.org/x/net` v0.63.0 | The address a UDP query was sent to (`ipv4`, `ipv6`) | Yes, and the DNS library needs it anyway. Update it: `GO-2026-7051` and `GO-2026-7052` are fixed in v0.64.0. `govulncheck` finds no call from minidns into the affected code. v0.65.0 is the latest |
| `modernc.org/sqlite` v1.64.0 | `internal/db` | Decided in ADR 0003. Not in the binary yet, because nothing calls `db`: the stripped `linux/arm64` binary is 8.69 MiB at `15811c0`, and will be about 12.5 MiB once `serve` opens the databases |

No other update was offered for a direct dependency.

## The state of automation

| Thing | State at `15811c0` |
| --- | --- |
| Task runner | A `Makefile` with `build-app` and `build-test` (`go test -race ./...`). The later commits add `api` and `api-check` |
| CI | None. There is no `.github/` or other CI configuration |
| Formatting check | None. `gofmt -l .` fails today, and exits with 0 when it does, so a script must test its output |
| Linters | No configuration |
| Vulnerability check | None |
| Fuzzing | One target, `FuzzListParser` |
| Benchmarks | Blocklist lookup and compile, and `MapOrVec`. None for answering a query |
| Builds for ARM | None. ADR 0003 measured them by hand |
| Binary size check | None |
| Release build | None |
| Review checklist | `.claude/agents/go-reviewer.md` describes a review for one tool. `AGENTS.md` says that shared instructions belong in `AGENTS.md` |

## What is good and should be kept

- **Files are replaced, never changed in place.** The compiled blocklist, a download and a new database
  are each written under another name and renamed when complete. The damaged-file and full-disk
  experiments found no way to lose a good file.
- **`db` keeps what it promises.** One write connection so that writers queue in Go, pragmas in the
  connection string so that a replaced connection gets them too, `BEGIN IMMEDIATE`, foreign keys checked
  before a migration commits, a damaged `config.db` never replaced. Each has a comment that says why.
- **Untrusted input has limits almost everywhere:** list size after decompression, line length, number
  of names, redirects, response headers, message size, relay hops, message ID length, the table of
  recent clients, HTTP timeouts on every server.
- **Privacy in errors and metrics.** A list's URL may hold a token, so errors name only the host, and
  metrics have no labels with names or client addresses.
- **Current Go, used with judgement:** `errors.AsType`, `sync.WaitGroup.Go`, `t.Context`,
  `testing/synctest`, `slog.DiscardHandler`, `crypto/rand.Text`, `context.WithoutCancel` for shutdown,
  `bytes.FieldsSeq`. `go fix` has nothing to suggest.
- **Comments explain reasons**, and documents state what was not tested. ADR 0003's list of what was not
  measured made this review faster.
- **Tests check behaviour.** The mutation experiment on `db` is the evidence: most breakages were caught
  by a test whose name says what broke.
