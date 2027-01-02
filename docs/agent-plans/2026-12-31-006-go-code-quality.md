# Go code quality: fixes, tools and practices

Status: draft. Nothing is started. [Seven decisions](#decisions-needed) shape parts of it, and steps 1 to
4 and tools 1 to 3 need none of them.

This plan turns the [review of the Go code](../agent-research/2026-12-31-009-go-code-review.md) into
work. The review covers commit `15811c0`. Finding numbers such as M1 and D2 refer to it, and it holds the
evidence for each. Three commits that came later (`app/api/`, the moved router) are not covered by either
document. 2027-01-02: the review calls the configuration database `config.db`. It is `cluster.db` now
([ADR 0003](../adr/0003-sqlite-for-storage.md)), and this plan uses the new name.

There are two parts. [Fixes](#fixes) repairs what the review found. [Tools and practices](#tools-and-practices)
is about not needing such a review to find the next ones.

## Fixes

Each step can be merged by itself. They are ordered by what protects a running home network first: the
DNS path that `minidns serve` uses today, then what must be right before `blocklist` and `db` are
connected to it, then the rest. Sizes: **S** is under an hour, **M** is half a day, **L** is more.

### Now: the DNS path in use

| # | Finding | Files | Change | Test that proves it | Size |
| --- | --- | --- | --- | --- | --- |
| 1 | M3 | `app/internal/blocklist/blocklist.go` | Delete the file: an empty type that nothing uses, and the one file that fails `gofmt` | `gofmt -l .` prints nothing | S |
| 2 | M1 | `app/internal/dnsserver/dnsservice.go`, `dnsmetrics.go` | A limit on forwards in progress for the whole service: a buffered channel of, say, 512 slots, as an option with that default. A query that finds no slot gets `SERVFAIL` at once and counts in `minidns_dns_refused_total{reason="busy"}`. Over the rate limit, drop a UDP query instead of answering `REFUSED` | An upstream that never answers, and 4 times the limit in queries: the number of goroutines stays near the limit, the rest are answered within milliseconds, and a query after the timeouts is answered normally | M |
| 3 | N1 | `app/internal/dnsserver/dnsservice.go` | `defer` a `recover` in `answerQuery`: log the panic and its stack, count `minidns_dns_panics_total`, answer `SERVFAIL` | A provider whose `NextServer` panics: the client gets `SERVFAIL`, the counter is 1, and the next query works | S |
| 4 | Dependencies | `app/go.mod`, `app/go.sum` | `go get golang.org/x/net@latest`, for `GO-2026-7051` and `GO-2026-7052` | `govulncheck ./...` reports no advisory for a required module | S |
| 5 | N2 | `app/internal/dnsserver/dnsservice_test.go` | A table of raw packets: empty, cut short, no question, two questions, a response, an unknown opcode. And `FuzzQuery`, which sends arbitrary bytes over UDP and TCP and then requires an answer to a good query | The tests themselves. Run the fuzz test for 10 minutes once before merging | M |
| 6 | M1, later | `app/internal/dnsserver/` | Share one forward between queries for the same name, type and class that are in progress. About 40 lines with a map and a mutex, no dependency | 100 queries at once for one name reach a counting upstream once | M |

Step 6 can wait for the cache, which needs the same key.

### Before `blocklist` is connected

| # | Finding | Files | Change | Test that proves it | Size |
| --- | --- | --- | --- | --- | --- |
| 7 | M2 | `app/internal/blocklist/blocklistdb.go`, `lookup.go` | `newBdbReader` takes the size of the file. `parseBucketIndex` requires `start <= end` for each bucket, compares in `int64`, requires the last offset to equal the size, and refuses a bucket over a fixed limit. `parseBodyUniqueSetList` refuses more than `bdbMaxSets` sets | The crafted index from the review as a test case. `FuzzBdbReader`, which corrects both checksums of the mutated file, opens it and looks up four names. Both also run as `linux/arm` (tool 4) | M |
| 8 | B1 | `app/internal/blocklist/` (a new small file) | `removeTempFiles(dir)` deletes `.blocklist-*.tmp`. Whatever starts the blocklist service calls it once | A directory with two such files and one other file: only the other one is left | S |
| 9 | B2 | `app/internal/blocklist/blocklistdb.go`, `downloader.go`, `compiler_test.go` | Attach the package comment, drop the unused fields and the numbered comments, use `replaceFile` in the downloader, test `CompileAllowlist` | `staticcheck` is clean for the package. Existing tests | S |

### Before `serve` opens the databases

| # | Finding | Files | Change | Test that proves it | Size |
| --- | --- | --- | --- | --- | --- |
| 10 | D2 | `app/internal/db/migrations_test.go` | `TestMigrationsKeepTheRules`: no embedded migration has `BEGIN`, `COMMIT`, `END`, `ROLLBACK`, `SAVEPOINT`, `VACUUM`, `ATTACH`, `PRAGMA user_version` or `PRAGMA foreign_keys` as a statement | Give the checking function a migration with `COMMIT` in it: it must be refused. A trigger with `BEGIN ... END`: it must pass | S |
| 11 | D4 | `app/internal/db/database_test.go`, `db_test.go`, `migrations_test.go` | Pin four behaviours: `cache_size`, the idle time of read connections, `cluster.db` closed when `local.db` fails, and a migration that another connection has applied in the meantime. Find out whether the order in `Database.Close` matters, and fix the comment or add the test | Each new test fails when its line of code is changed back, as tried in the review | M |
| 12 | D3 | `app/internal/db/db.go`, `app/cmd/minidns/serve.go` | After [decision 1](#decisions-needed): move a newer `local.db` aside like a damaged one, and let `serve` answer DNS when only `local.db` cannot be opened | `TestOpenRefusesNewerDatabase` changes for `local.db`. A test of `serve` with a `local.db` that is a directory: DNS answers, and a warning is logged | M |
| 13 | D1 | `app/internal/db/database.go`, `db.go` | After [decision 2](#decisions-needed): `db.IsDamaged(err)`, a marker file that `Databases.ReportDamage` writes for `local.db`, and `Open` moves a marked `local.db` aside | The review's zeroed-pages case: the first `Open` works, a query fails and is reported, the second `Open` gives an empty `local.db` and keeps `local.db.damaged` | M |
| 14 | D6 | `app/internal/db/db.go` | An exclusive lock on `minidns.lock` in the data directory, held until `Close` | A second `Open` on the same directory fails with an error that says another minidns uses it | S |
| 15 | D7 | `app/internal/db/db.go`, `database.go` | Accept a nil logger. Add `journal_size_limit` to the pragmas | `Open(ctx, dir, nil)` with a damaged `local.db`. The pragma in `TestPragmasOfEveryConnection` | S |
| 16 | D5 | `app/internal/db/schema_test.go` | Compare the rows of every table that is not empty in either database. Do this with the first migration that inserts rows, not before | A copy of the schema with one `INSERT` added must be noticed | S |

### When there is time

| # | Finding | Files | Change | Test that proves it | Size |
| --- | --- | --- | --- | --- | --- |
| 17 | R1 | `app/internal/ratelimiter/` | Delete `tokenbucket.go` and the `RateLimiter` interface. Refuse rates over 1,000,000,000. One constructor for `ClientRateLimiter`. Give the clock to the constructor | A rate of 2,000,000,000 is refused. Existing tests | S |
| 18 | Tests | `app/cmd/minidns/serve_test.go` | One test that starts `serve` on free ports with a fake upstream, sends a DNS query and an HTTP request, and stops it. This is the first test of the "Quick" tier of RFC 0014. It needs a way to give `serve` its upstream | The test | M |
| 19 | S1 | `app/internal/utl`, `app/pkg/`, several packages | After [decisions 5 and 6](#decisions-needed): rename `utl`, move `pkg/hashing` to `internal/`, delete `pkg/alg`, add the missing comments, rename `DnsExchangePolicy` | The linters of tool 3 are clean | M |
| 20 | N3 | `app/internal/resolver/resolver.go` | Look up the two counters of a server once, not for each query. Only if the benchmark of tool 6 shows that it matters | `BenchmarkForward` before and after, compared with `benchstat` | S |
| 21 | C1 | `app/internal/cluster/postoffice.go`, `envelope.go` | Remember the reply with the ID of a message, and send it again for a repeat. Do this when the first message with a real reply is added | The same envelope delivered twice gets the same reply, and the handler runs once | S |

## Tools and practices

What exists at `15811c0`: a `Makefile` with a build and a test target, one fuzz test, three benchmarks, and
rules in `AGENTS.md` that nothing checks. The `check`, `size` and `test-arm` targets, the linter
configuration and the command of each tool were run on the code. The `fuzz`, `bench` and `release` targets
and the CI file are written here and were not run as they stand. The times are from an Apple M4 Pro with
warm caches. A cold run in CI will take longer, mostly to download modules.

```mermaid
flowchart LR
    edit["Change the code"] --> local["make check<br/>about 10 s"]
    local --> ci["CI on every change<br/>check, lint, vulnerabilities,<br/>ARM builds and sizes, tests as linux/arm"]
    ci --> nightly["Nightly<br/>fuzzing, vulnerabilities again"]
    ci --> release["Before a release<br/>benchmarks compared,<br/>reproducible build, checksums"]
    nightly -. "a failure becomes a test case" .-> edit
```

### 1. One command for what `AGENTS.md` already requires

- **Catches today:** M3. `gofmt -l .` fails at `HEAD` because three separate commands are easy to forget,
  and because `gofmt -l` exits with 0 when it lists a file.
- **Cost:** about 7 seconds: `gofmt` 0.1 s, `go vet` 0.2 s, `go test -race` 6.3 s, `go vet` for
  `linux/arm` 0.2 s. No dependency, no new file.
- **Where:** locally before every change is finished, and as the first step of CI.

```make
.PHONY: check
# What AGENTS.md requires before a Go change is finished.
check:
	@cd app && files=$$(gofmt -l .) && test -z "$$files" || { echo "not formatted with gofmt: $$files"; exit 1; }
	cd app && go vet ./...
	cd app && GOOS=linux GOARCH=arm GOARM=7 go vet ./...
	cd app && go test -race -shuffle=on ./...
```

`-shuffle=on` runs the tests in random order, which finds tests that depend on each other. Three such runs
passed in the review. Then change `AGENTS.md` to say "run `make check`", and keep the three commands as
the explanation of what it does.

### 2. CI that runs it

- **Catches today:** the same as tool 1, but for everyone and every change, including changes by agents.
  It is also the only place where tools 4, 5 and 7 can run without each contributor setting them up.
- **Cost:** one workflow file. A run of a few minutes. Nothing of the project leaves the CI provider.
  Where it runs is [decision 3](#decisions-needed), and open question 2 of RFC 0014.
- **Where:** on every push and pull request that touches `app/` or the `Makefile`.

A sketch for GitHub Actions, because the module path names GitHub. Pin each action to the commit of its
current release, which is not looked up here:

```yaml
# .github/workflows/go.yml
name: go
on:
  push: { paths: ["app/**", "Makefile", ".github/workflows/go.yml"] }
  pull_request: { paths: ["app/**", "Makefile", ".github/workflows/go.yml"] }
permissions: { contents: read }
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@<commit>
      - uses: actions/setup-go@<commit>
        with: { go-version-file: app/go.mod }
      - run: make check
      - run: make lint          # tool 3
      - run: make vuln          # tool 5
      - run: make size          # tool 7, builds both ARM targets
      - run: make test-arm      # tool 4, needs QEMU set up first
```

### 3. A small set of linters

- **Catches today:** the unused fields and `for i, _` loops in `blocklistdb.go` (`staticcheck`, `unused`),
  the detached package comment and the missing comments and names of S1 (`revive`), the `gofmt` failure,
  and `err == bufio.ErrBufferFull` (`errorlint`). As stores are written on `db`, `sqlclosecheck` and
  `rowserrcheck` catch the two classic mistakes with `database/sql`: rows that are not closed, and
  `rows.Err` that is not checked. A leaked `*sql.Rows` on the only write connection would stop all
  writes.
- **What it does not catch:** none of M1, M2, D1 or D2. Linters are for the steady small things.
- **Cost:** `golangci-lint` 2.16.0 is one binary, not a Go dependency. 2.7 s cold, 0.5 s after that. One
  file, `app/.golangci.yml`. With this set, `15811c0` has 28 reports: 21 from `revive`, 4 `unused`, 2
  `gofmt`, 1 `errorlint`. Step 19 clears them.
- **Where:** `make lint` locally, and in CI. Pin the version in CI.

```yaml
# app/.golangci.yml
version: "2"
linters:
  default: none
  enable:
    - govet
    - staticcheck
    - unused
    - ineffassign
    - errorlint
    - bodyclose
    - nilerr
    - sqlclosecheck
    - rowserrcheck
    - revive
  settings:
    revive:
      rules:
        - name: exported
        - name: package-comments
        - name: var-naming
formatters:
  enable:
    - gofmt
```

```make
lint:
	cd app && golangci-lint run ./...
```

Tried and **not** proposed, with the number of reports at `15811c0`:

| Linter | Reports | Why not |
| --- | --- | --- |
| `errcheck` | 22 outside tests, 50 with tests | Every one is a deliberate `Close`, `Remove` or `Write` to an HTTP response whose error cannot be acted on. It would cost 22 `//nolint` comments or a list of exceptions as long as the findings |
| `gosec` | 54 | None is a real problem. 12 are integer conversions in the blocklist writer that are bounded just above. It did not report the one conversion that M2 is about |
| `noctx` | 30 | Asks for `net.ListenConfig` where `net.Listen` at start is fine |
| `contextcheck`, `gocritic` | 2 each | Style, or wrong here: the shutdown must not use the cancelled context |

No rule of [the code standards](../dev-doc/CODE_STANDARDS.md) (generic names, functions that return a bool
named as a question) can be checked by a linter in this set. They stay in the review checklist, tool 10.

### 4. The tests as `linux/arm`

- **Catches today:** M2 panics only on 32-bit. RFC 0002 names 32-bit `linux/arm` as a target, ADR 0003
  already requires this run for an update of the SQLite driver, and nothing does it.
- **Cost:** Docker, and an emulator for ARM where the machine is not ARM. No Go dependency, and no new
  file. The target below took 25 seconds in the review, with every package passing. Tests that compute a
  lot are about ten times slower under emulation.
- **Where:** CI on every change. Locally when touching `blocklist`, `db` or `pkg/hashing`.

```make
# Run the tests as a 32-bit ARM program. Needs Docker, and an emulator on a machine that is not ARM.
test-arm:
	cd app && for pkg in $$(go list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.Dir}}{{end}}' ./...); do \
	  (cd $$pkg && CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go test -c -o arm.test .) || exit 1; \
	done
	docker run --rm --platform linux/arm/v7 -v "$$PWD/app":/src alpine:3 sh -c \
	  'for t in $$(find /src -name arm.test); do (cd $$(dirname $$t) && ./arm.test -test.count=1) || exit 1; done'
	find app -name arm.test -delete
```

Each test binary is built beside its package and run from there, because some tests read files by a
relative path, such as `sql-schema.sql`. `.gitignore` already covers `*.test`.

### 5. `govulncheck`

- **Catches today:** two advisories for `golang.org/x/net` v0.63.0. minidns does not call the affected
  code, and `govulncheck` says so, which is what makes it better than a list of outdated modules: it is
  quiet unless the code is affected.
- **Cost:** 1.4 s. No dependency if it is run with a pinned version. It asks `vuln.go.dev` for the
  database and sends the module names of `go.mod`, as `go mod download` does.
- **Where:** CI on every change, and CI on a schedule once a week, because new advisories appear without
  any change to the code.

```make
vuln:
	cd app && go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
```

Tools are pinned with `go run package@version`, here and below, and not with `tool` lines in `go.mod`.
Those would add the tools' own dependencies to the `go.sum` of the product, whose length ADR 0003 counts
as a cost.

### 6. Fuzz tests for everything that parses untrusted input

- **Catches today:** nothing new in 20 seconds on the one existing target (2.4 million inputs). It is
  proposed for what it will catch: `AGENTS.md` and RFC 0014 both require that parsers never panic, and
  only one of the five parsers has a fuzz test.
- **A caution from the review:** 20,000 randomly changed blocklist files did not find M2. The crafted file
  did. A fuzz test needs help to get past checksums (correct them in the test), and a finding from review
  should always be added as a named case.
- **Cost:** no dependency: fuzzing is part of `go test`. The seed inputs run with every `go test`, in
  milliseconds. Real fuzzing takes minutes for each target, so it runs nightly.
- **Where:** seeds in `make check`. Nightly in CI: 5 minutes for each target. A failing input is written
  to `testdata/fuzz/`: commit it with the fix, and it runs forever after.

| Target | Package | Input | Must hold |
| --- | --- | --- | --- |
| `FuzzListParser` (exists) | `blocklist` | A list | Accepted names are valid |
| `FuzzBdbReader` (step 7) | `blocklist` | A compiled file, checksums corrected | No panic, no buffer over a limit, on 64-bit and 32-bit |
| `FuzzQuery` (step 5) | `dnsserver` | A UDP or TCP payload | No panic, and a good query is still answered |
| `FuzzEnvelope` | `cluster` | The body of a message | No panic, and the handler sees only valid envelopes from the sender |
| `FuzzDownload` | `blocklist` | A response body, plain or gzip | No panic, the size limit holds, no file is left on failure |

```make
# One target at a time: go test accepts only one -fuzz pattern per package.
fuzz:
	cd app && go test ./internal/blocklist -run '^$$' -fuzz FuzzListParser -fuzztime 5m
	cd app && go test ./internal/blocklist -run '^$$' -fuzz FuzzBdbReader -fuzztime 5m
	cd app && go test ./internal/dnsserver -run '^$$' -fuzz FuzzQuery -fuzztime 5m
```

### 7. Binary size and ARM builds

- **Catches today:** nothing is over the limit: 9,109,664 B for `linux/arm64` and 9,633,952 B for
  `linux/arm` v7, stripped. It is proposed because the limit of RFC 0002 is 20 MB, SQLite will take the
  binary to about 13.1 MB when `serve` uses `db`, and the API, the embedded UI and DoH are still to come.
  One dependency can take the rest. It also proves on every change that both targets build without cgo.
- **Cost:** 0.5 s for each target with a warm cache. No dependency. One small file with the sizes.
- **Where:** CI on every change. The job fails over the limit, and prints the growth since the recorded
  size, so that a change which adds a megabyte is seen in review and not at the limit.

```make
size_limit := 20000000
size:
	@cd app && for target in arm64: arm:7; do \
	  arch=$${target%%:*}; arm=$${target##*:}; \
	  CGO_ENABLED=0 GOOS=linux GOARCH=$$arch GOARM=$$arm go build -trimpath -ldflags="-s -w" -o ../bin/minidns-linux-$$arch ./cmd/minidns || exit 1; \
	  size=$$(wc -c < ../bin/minidns-linux-$$arch); echo "linux/$$arch: $$size bytes"; \
	  test $$size -le $(size_limit) || { echo "over the limit of $(size_limit) bytes in RFC 0002"; exit 1; }; \
	done
```

Record the two numbers in `docs/dev-doc/` with the commit, and update them when a change is meant to
grow the binary.

### 8. Benchmarks, and a way to see a regression

- **Catches today:** nothing, because there is no benchmark of the query path at all. RFC 0002 sets
  targets (p99 under 2 ms added to a forwarded answer, 2,000 queries per second) and says that each
  needs a benchmark before it counts as met. N3 cannot be judged without one.
- **To add:** `BenchmarkAnswerQuery` in `dnsserver` (a query through the service to an upstream in the
  same process, over UDP), `BenchmarkForward` in `resolver`, `BenchmarkConsumeOne` in `ratelimiter` with
  many clients. `BenchmarkLookup` and `BenchmarkCompile` exist.
- **Cost:** `benchstat` is run with `go run`, so no dependency. Ten runs of each benchmark take a few
  minutes.
- **Where:** not as a gate in CI: shared CI machines vary by more than the changes to be found. Run it
  when a change touches the query path, and paste the comparison into the description of the change.
  Before a release, run it on the reference machine, as RFC 0014 says, and keep the result file in
  `docs/dev-doc/benchmarks/` so that the next release has something to compare with.

```make
bench:
	cd app && go test -run '^$$' -bench . -benchmem -count 10 ./... | tee ../bin/bench-new.txt
# Compare with a run saved from the commit before the change:
#   go run golang.org/x/perf/cmd/benchstat@latest bin/bench-old.txt bin/bench-new.txt
```

### 9. Reproducible release builds

- **Catches today:** nothing. There is no release yet. It is cheap to set up before the first one, and
  it is what lets someone check that a published binary was built from the published source.
- **Verified in the review:** two builds of one target on one machine, with the flags below, are
  identical byte for byte.
- **What it takes:** `CGO_ENABLED=0`, `-trimpath`, the Go version fixed by `go 1.27.5` in `go.mod`, a
  clean checkout of a tag, and no time or host name in the binary. The version comes from the commit that
  Go already records (`runtime/debug.ReadBuildInfo`), not from a `-X` flag with a date.
- **Cost:** a `release` target and a file of SHA-256 sums. No dependency.
- **Where:** a release job in CI, started by a tag.

```make
release:
	@test -z "$$(git status --porcelain)" || { echo "the working tree is not clean"; exit 1; }
	cd app && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 GOFLAGS=-mod=readonly go build -trimpath -ldflags="-s -w" -o ../bin/release/minidns-linux-arm64 ./cmd/minidns
	cd app && CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 GOFLAGS=-mod=readonly go build -trimpath -ldflags="-s -w" -o ../bin/release/minidns-linux-armv7 ./cmd/minidns
	cd bin/release && shasum -a 256 minidns-* > SHA256SUMS
```

Not checked: that two different machines give the same bytes. Check that once, between a contributor's
machine and CI, before promising it.

### 10. A review checklist

- **Catches today:** the findings that no tool found. Each line below comes from one.
- **Cost:** one page in `docs/dev-doc/`, written for any contributor, and a pointer to it from `AGENTS.md`.
  `.claude/agents/go-reviewer.md` then points to it too, instead of holding its own list, as `AGENTS.md`
  asks of tool-specific files.
- **Where:** read by the author before a change is finished, and by the reviewer.

Proposed content:

1. **Input from outside** (DNS packet, list, cluster message, file on disk): is every size taken from it
   checked before memory is allocated or a slice is cut? Is arithmetic on it done in a type that cannot
   wrap, and right on 32-bit? Is there a fuzz test, and a named case for each bug found? (M2)
2. **Work started by a client:** is there a limit over all clients, and not only for each one? What
   happens when the upstream, the disk or the peer is slow? (M1)
3. **A new goroutine:** what stops it, and what happens if it panics? (N1)
4. **A file that is written:** is it written under another name and renamed? What is left behind after a
   kill in the middle, and what removes it? (B1)
5. **A failure of something that is not DNS:** can DNS still start and answer? (D3)
6. **A migration:** only statements that can run in one transaction, no `INSERT` without column names,
   and the same change in `sql-schema.sql`. (D2, D5)
7. **SQL in Go:** columns are named in `SELECT` and `INSERT`, rows are closed, `rows.Err` is checked.
8. **A new test:** change the line it is meant to protect, and see it fail. (D4)
9. **A new dependency:** justified in the description, with what it adds to the stripped binary. (RFC 0002)
10. **Names and comments:** as in the code standards. A comment says why, not what.

Point 8 is the cheapest practice in this plan and found the most in `db`. Doing it by hand for a new
package takes about an hour.

### What not to adopt

| Thing | Why not |
| --- | --- |
| `errcheck`, `gosec`, `noctx` | See tool 3: many reports, none real |
| A required coverage percentage | Coverage is 84% to 100% for each package that has tests. A threshold invites tests that run lines without checking anything, and D4 shows that covered lines can still be unprotected. Print the coverage in CI and look at it in review |
| A mutation testing tool in CI | Slow, and noisy on code that talks to files and sockets. The hand-made version in point 8 of the checklist gives most of the value |
| Benchmarks that fail CI | Too much noise on shared machines. See tool 8 |
| GoReleaser or a similar release tool | Two targets and one checksum file fit in a `Makefile` target. Reconsider with container images and package formats |
| A framework for pre-commit hooks | It brings its own runtime and configuration. An optional three-line `.githooks/pre-commit` that runs `gofmt -l` and `go vet` is enough, and CI is the gate either way |
| `tool` lines in `go.mod` | They add the tools' dependencies to the product's `go.sum`. See tool 5 |
| `deadcode` in CI, for now | At `15811c0` it lists all of `blocklist` and `db`, correctly, because nothing uses them yet. Run it by hand after they are connected, then decide |

### Order of adoption

1. **Tool 1, `make check`,** with step 1 of the fixes, so that it passes. Ten minutes, and it makes the
   existing rules checkable.
2. **Tool 2, CI,** running tool 1, then tools 5 (`govulncheck`), 7 (sizes, ARM builds) and 4 (tests as
   `linux/arm`) as they are added. This is the step that makes the rest stick.
3. **Tool 6, fuzz tests,** together with steps 5 and 7 of the fixes, which write the two most important
   ones.
4. **Tool 10, the checklist.** It can be written at any time. It is fourth only because the first three
   remove things from it.
5. **Tool 3, linters,** after step 19 has cleared the 28 reports, or with those as a first change.
6. **Tool 8, benchmarks,** before the cache and blocking are built, so that there is a "before".
7. **Tool 9, release builds,** before the first release.

## Decisions needed

1. **What should `serve` do when only `local.db` cannot be opened** (D3)? Proposed: move a `local.db` from
   a newer version aside like a damaged one, and for any other error start DNS without statistics and
   log a warning at every start. The alternative is to refuse to start, as now. Since 2027-01-02 `local.db` also
   holds the log of starts from which a node knows that it keeps crashing
   ([RFC 0007](../rfc/0007-cluster-health.md)). Without the file it cannot enter safe mode.
2. **How should a damaged `local.db` be found** (D1)? Proposed: when a query on it fails with damage,
   mark it and replace it at the next start. In addition, or instead: `PRAGMA quick_check` in the
   background after each start, which needs a measurement on an SD card first.
3. **Where does CI run?** This is open question 2 of RFC 0014. The module path suggests GitHub Actions.
   The 32-bit test run needs an ARM machine or an emulator there.
4. **Is the limit on forwards in progress a setting** (M1), and what is its default? Proposed: a default
   of 512, which is about 7 MiB at worst, and no setting until someone needs one.
5. **How is time faked in tests?** RFC 0014 (draft) wants one clock interface and no direct use of
   `time`. The code has both a clock that is passed to every call and direct use with
   `testing/synctest`. Proposed: `testing/synctest` for single packages, and the clock interface only
   where the cluster simulation of RFC 0015 needs a different time on each node. Then the check that
   RFC 0014 wants in CI applies to those packages only.
6. **Do type names repeat the package** (`cluster.ClusterService` or `cluster.Service`), and does
   anything live in `pkg/`? Either answer is fine. One line in the code standards settles it for good.
7. **Is `cobra` worth keeping** for two commands and eleven flags? It is the one direct dependency that
   the standard library could replace in an afternoon. If more commands are planned, keep it.
