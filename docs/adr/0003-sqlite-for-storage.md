# 0003: SQLite for storage, in two files

- Status: Proposed
- Date: 2026-12-31

## Context

minidns must keep its configuration, the journal of changes that nodes will sync, and data of its own such
as statistics and the state of downloads. It often runs on a Raspberry Pi with an SD card, where the
power can fail at any time. The program must cross-compile without a C compiler.

[RFC 0004](../rfc/0004-configuration.md) proposes SQLite, and the [schema](../../app/sql-schema.sql) is
written for it, but no ADR recorded the choice. DNS queries are answered from memory and never read the
database.

## Decision

1. **SQLite is the store, through `modernc.org/sqlite`,** a translation of SQLite to Go that needs no cgo.
   The code uses `database/sql` and SQL. There is no ORM, query builder or migration library.
2. **There are two files in the data directory.** `config.db` holds what nodes sync, and `local.db` what
   belongs to one node.
3. **`local.db` can be lost, `config.db` cannot.** A damaged `local.db` is renamed to `local.db.damaged` and
   created again, with a warning in the log. A damaged `config.db` is an error and is left as it is.
4. **Migrations are numbered SQL files inside the program,** a sequence for each database. The number of the
   last one applied is in `PRAGMA user_version`. Each runs in one transaction together with the new
   number, so a failure leaves the version before it.
5. **There is no way back to an older schema.** A program refuses a database that is newer than it knows.
6. **Each database is in WAL mode, with one connection for writes and up to two for reads.** `config.db`
   syncs to disk at every commit (`synchronous=FULL`). `local.db` does so only at checkpoints (`NORMAL`),
   which saves writes to the SD card, and may lose its last few transactions in a power failure.

`app/internal/db` implements this.

## Costs

### Measured for this ADR

`cmd/minidns` at commit `6277ab8`, without and with a call that opens the databases, built with Go 1.27.5,
`modernc.org/sqlite` v1.64.0 and `CGO_ENABLED=0`:

| Target | Build | Before | After | Added |
| --- | --- | --- | --- | --- |
| darwin/arm64 | default | 13,664,194 B (13.03 MiB) | 19,837,186 B (18.92 MiB) | 6,172,992 B (5.89 MiB, 45%) |
| darwin/arm64 | stripped | 9,278,658 B (8.85 MiB) | 13,226,146 B (12.61 MiB) | 3,947,488 B (3.76 MiB, 43%) |
| linux/arm64 | default | 13,368,287 B (12.75 MiB) | 19,623,985 B (18.71 MiB) | 6,255,698 B (5.97 MiB, 47%) |
| linux/arm64 | stripped | 9,109,664 B (8.69 MiB) | 13,107,360 B (12.50 MiB) | 3,997,696 B (3.81 MiB, 44%) |
| linux/arm, `GOARM=7` | default | 13,820,923 B (13.18 MiB) | 20,029,260 B (19.10 MiB) | 6,208,337 B (5.92 MiB, 45%) |
| linux/arm, `GOARM=7` | stripped | 9,633,952 B (9.19 MiB) | 13,762,720 B (13.13 MiB) | 4,128,768 B (3.94 MiB, 43%) |

The default build is `go build ./cmd/minidns`. The stripped one adds `-trimpath -ldflags="-s -w"`, and is what
the limit of 20 MB in [RFC 0002](../rfc/0002-product-requirements.md) applies to.

- **Where it comes from:** for linux/arm64, `go tool nm -size` puts 1.8 MB of code and data in
  `modernc.org/sqlite/lib`, the translated SQLite, and 0.1 MB in `modernc.org/libc`. `minidns`'s own
  package is 13 KB.
- **Modules:** 7 more in the program, 9 more in `go.mod`. `go.sum` grows by 48 lines, from 24 to 72. It
  names 24 more modules, most of which are only used to build or test the driver.
- **32-bit ARM:** the tests of `app/internal/db` pass as a `linux/arm` program in an ARMv7 container. That was
  on an Apple computer, not on a Raspberry Pi.

### Taken from earlier research

These were not measured again:

- `bbolt` would add 0.26 MB and one module. With little data, SQLite took 12.9 MB of memory where `bbolt`
  took 10.0 MB and no database 9.7 MB. See
  [DNS library and storage](../agent-research/2026-12-26-001-dns-library-and-storage.md).
- Looking up a name in a table of 2 million takes 6 to 7 µs, and most of that is the call through
  `database/sql`. See [blocked names in SQLite](../agent-research/2026-12-30-001-blocked-names-in-sqlite.md),
  which is also why blocked names stay in files of their own.

## Alternatives considered

- **`bbolt`.** Much smaller. But lists, filters, history and statistics would each need index code that we
  write and test, and nothing would check references between rows.
- **SQLite with cgo.** The original C code, but every target would need a C compiler and library.
- **One file.** One transaction could cover everything. But statistics are written every few minutes, and
  damage or a full disk caused by them would then affect the configuration.
- **Files such as JSON or YAML.** No dependency, but no transactions over several items and no journal that
  can be searched.
- **A migration library.** It would add a dependency for about 100 lines of code.
- **Moving a damaged `config.db` aside too.** DNS would start, but without the household's configuration,
  and in a cluster an empty node could be taken for a valid one.

## Consequences

- Stores can use transactions, constraints and SQL, and `sqlite3` opens the files for inspection.
- The program grows by nearly half, and stays below its limit.
- The driver is large generated code that we cannot review in full. An update of it needs the tests on
  32-bit ARM as well.
- After an upgrade that migrates, going back needs a copy of the databases from before. minidns does not make
  one yet.
- Only damage that shows when a file is opened is found at the start. Damage in a page that is not read then
  shows as an error later. A full check would read the whole file, which delays the start on an SD card.
- Starting from the last known good configuration when `config.db` is damaged
  ([RFC 0016](../rfc/0016-failure-modes.md)) is not built yet. Until then minidns cannot open its databases
  in that case.
- The data directory must be on a file system that supports WAL mode, which network file systems often do not.

Not tested: a real Raspberry Pi, an SD card, a power failure, a full disk, and memory use in the finished
program.
