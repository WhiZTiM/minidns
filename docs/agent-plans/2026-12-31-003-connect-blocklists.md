# Connect Blocklists to the server

Status: draft. No step is started, but other work has since built parts of steps 2 and 4.
[Three decisions](#decisions-needed) come first. Brought in line with the RFCs on 2027-01-02.

The Blocklists page becomes the first page of the web UI that works for real: a person adds a list on
the page, and minidns blocks the names on it. It also tries out the API design of
[RFC 0008](../rfc/0008-api-design.md) on one area before the others are built on it.

## What exists

- `app/internal/blocklist` downloads a list, compiles lists into one file and looks a name up in it.
  Nothing outside the package uses it yet, and the lookup is not exported.
- The DNS server forwards every query. It blocks nothing.
- `app/internal/db` opens and migrates the two databases, `cluster.db` and `local.db`. `serve` does not use
  it yet, so the server stores nothing and has no data directory.
- `app/api` has the envelope, the errors, `If-Match` and the middleware of the API, and serves its
  [description](2026-12-31-005-openapi-description.md). The blocklist operations are described there and
  marked as planned. None exists on the server.
- The page is built, with example data in `ui/svelte/src/api/blocklists.ts`.

## The result

```mermaid
flowchart LR
    page["Blocklists page"] -- "/api/v1/dns/blocklists" --> api["API"]
    api --> store[("cluster.db<br/>subscriptions, journal")]
    api -- "changed" --> service["Blocklist service"]
    service -- "download, compile" --> files["lists/"]
    service --> state[("local.db<br/>state of each list")]
    service -- "swap the compiled file" --> lookup["Lookup in memory"]
    dns["DNS server"] -- "is it blocked?" --> lookup
```

## Steps

Each step works and is tested by itself, and is one commit or a few.

1. **Block names.** Give the blocklist package an exported lookup whose compiled file can be replaced
   while queries are answered. The DNS server asks it before forwarding. An allowlist wins over a
   blocklist. If a lookup fails, the name is not blocked and the failure is counted, so that a bad disk
   does not stop DNS.
2. **Store.** Add `--data-dir` and open both databases with `app/internal/db`. The tables exist and are
   described in [`sql-schema.sql`](../../app/sql-schema.sql). A subscription is a row of `item` in
   `cluster.db`, of the type `list_subscription` with the list's URL as its ID. Every write also appends one
   changeset to `journal`, in the same transaction, as [RFC 0006](../rfc/0006-clustering-data.md) describes.
   The state of the downloads is `list_state` in `local.db`. Showing the changes on a page, and undoing them,
   comes later.
3. **Keep lists current.** A blocklist service downloads one list at a time: at once when it is new or
   its address changed, then daily. It compiles after a change and swaps the file. A failed download
   keeps the last good copy and is tried again after a growing wait. After a restart, names are blocked
   from the compiled file on disk, before anything is downloaded. The downloader gains three things
   that the page shows already: progress, refusing a web page, and refusing a list that shrank a lot.
4. **API.** List, add, change, delete and refresh, with the envelope, the errors and `If-Match` of
   RFC 0008. The `ETag` is the `rev` of the item, which is the `seq` of the changeset that last wrote it.
   Bodies are limited in size. A list's address may hold a token, so it is never logged.
5. **Page.** `src/api/blocklists.ts` sends requests. The example data moves behind the same functions
   for development and the existing tests. A second command, `npm run dev:server`, passes `/api` on to a
   minidns running with `--dev`. Pages that are not connected yet say so in that mode, so that example
   data is never taken for real.
6. **Try it whole.** One test starts minidns with a list from a local test server, adds it through the
   API and sees a DNS query blocked, also after a restart. Then the same by hand in the browser.

## Safety until people can sign in

There is no signing in yet, so whoever reaches the API could change what the house can open. Until then
the API is served only with `--dev`, and only if the HTTP address is a loopback address. It checks
`Host` and `Origin` from the first day, because a web page open in the same browser could reach it
otherwise.

## Where the page and the server differ

| On the page | In this plan |
| --- | --- |
| Who a list applies to | Everyone. The choice is hidden when connected, because simple rules and schedules will replace it |
| Queries blocked by each list | Hidden until there are statistics |
| Names shared with other lists | Hidden, unless the compiler can count them cheaply |
| An address can be changed | The address identifies a list in the schema, so the server deletes the item and creates another in one changeset, and the page follows to the new one |
| "The name does not exist" is the built-in answer for a blocked name | The schema and RFC 0010 say `0.0.0.0` and `::`. See decision 3 |

## Decisions needed

1. **SQLite.** [ADR 0003](../adr/0003-sqlite-for-storage.md) now proposes `modernc.org/sqlite`, with what it
   costs and a test run on 32-bit ARM. `app/internal/db` is built on it. A maintainer still has to accept
   the ADR. Recommended: accept it.
2. **API by hand or with a framework.** Recommended: by hand on `net/http`, as the
   [comparison](../agent-research/2026-12-31-005-openapi-frameworks-binary-cost.md) concludes. What exists in
   `app/api` is written that way, and the OpenAPI document has been written already. The ADR is step 1 of
   [its plan](2026-12-31-005-openapi-description.md).
3. **The answer for a blocked name.** Recommended: `0.0.0.0` and `::`, as in the RFC, and correct the
   page.

## Not part of this

Signing in, client groups, the rules and schedules for lists, statistics, names allowed or blocked by
hand, "Why?" and Lookup, exchanging lists between nodes
([ADR 0002](../adr/0002-nodes-sync-blocklists-and-compile-their-own.md), still proposed), and building
the web UI into the program.

## Checks

- `gofmt -l .`, `go vet ./...` and `go test -race ./...` in `app/`. No test uses the internet or port 53.
- `npm run check`, the build and all UI tests in three browsers.
- Memory and time for a lookup while a file is swapped, with two million names, against the budget in
  [RFC 0002](../rfc/0002-product-requirements.md).
- Size of the program before and after.
