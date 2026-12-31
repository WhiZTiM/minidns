# Describe the API in OpenAPI, generate types from it, and serve it

Status: in progress. The description of its own endpoint, `make api`, its handler and the API reference page of step 8 are
done. [Three decisions](#decisions-needed) come before the rest. A fourth,
[the page that shows the description](#the-page-that-shows-the-description), is made: we build our own.

The API of [RFC 0008](../rfc/0008-api-design.md) gets a hand-written OpenAPI 3.1 description. Go types
for the server and TypeScript types for the web UI are generated from it, and the server serves the
description as JSON. The web UI gets [a page of our own](#the-page-that-shows-the-description) to
read and try it. No third-party viewer is embedded.
Handlers stay hand-written on `net/http`, as the
[comparison of frameworks](../agent-research/2026-12-31-005-openapi-frameworks-binary-cost.md)
recommends.

## What exists

- No ADR records the choice to write the API by hand. Only ADR 0001 and 0002 exist, and RFC 0008 still
  asks as open question 4 whether there should be an OpenAPI document.
- The router serves `/healthz`, `/metrics`, a JSON 404 for `/api/` and a placeholder for the UI. There
  is no endpoint under `/api/v1` yet.
- The UI has its own types and example data in `ui/svelte/src/api/*.ts`, about 2,700 lines. They show
  what each page needs, and they have uncommitted changes that this work must not touch.
- There is no CI. The `Makefile` builds and tests the server.

## The result

```mermaid
flowchart LR
    src["app/api/openapi/*.yaml<br/>written by hand, one file per area"]
    src -- "Redocly: lint, bundle" --> bundle["openapi.gen.json"]
    bundle -- "oapi-codegen, models only" --> gotypes["types.gen.go"]
    bundle -- "openapi-typescript" --> tstypes["ui/svelte/src/api/schema.gen.ts"]
    bundle -- "gzip, go:embed" --> server["minidns"]
    server --> json["GET /api/v1/openapi.json"]
    gotypes --> handlers["Handlers, by hand"]
    tstypes --> client["client.ts, by hand"]
    bundle --> test["Test: routes and description agree"]
```

Generated files are checked in, so `go build` and `npm run build` need no generator and no network.
The generators are development tools only: none of them appears in `app/go.mod` or is linked into the
server.

## Steps

Each step is one commit or a few.

1. **ADR.** Propose the next free ADR: the API is written by hand on `net/http`, a hand-written
   OpenAPI 3.1 document is the contract, types are generated from it, and tests keep the two in step.
   It stays `Proposed` until a maintainer accepts it. RFC 0008's open question 4 then points to it.
2. **Foundations of the description.** `openapi.yaml` with what every operation shares: the bearer
   token and the session cookie with `X-CSRF-Token`, the headers `X-Host`, `Idempotency-Key`,
   `If-Match`, `ETag`, `Retry-After` and `X-Request-Id`, the envelope with its variants for writes,
   lists and fanned-out reads, the error body with its codes as an enum, one shared response for each
   error status, and paging. Every string, list and number has a bound.
3. **The areas**, one file each, in this order: blocking, setup and session, zones with names and
   records, clients, upstreams and routing, lookup, settings, cluster and health, observation,
   administration, backup. The shapes come from RFCs 0005 to 0013, `app/sql-schema.sql` and the UI's
   types. Where those disagree, the difference goes in a list at the end of this plan instead of being
   settled silently.
4. **Generation.** `make api` lints and bundles the description, then generates:
   - `types.gen.go` with oapi-codegen v2 in models-only mode. Union types are excluded and written by
     hand in `unions.go`, which keeps `oapi-codegen/runtime` out of the server. The generator is pinned
     in a module of its own, `app/tools/`.
   - `schema.gen.ts` with openapi-typescript, a new dev dependency of `ui/svelte`, as is Redocly CLI.

   `make api-check` runs the same and fails if a checked-in file changes.
5. **Serve it.** A package `app/api` embeds the bundle gzipped and serves it at
   `GET /api/v1/openapi.json`, with an `ETag`, and unpacked for a client that does not accept gzip.
   The router mounts it. It holds no secret, so it is served without signing in.
6. **Keep them in step.** The API's routes are registered from one table. A test reads the embedded
   bundle with `encoding/json` and fails if a route has no operation or an operation has no route, unless the
   operation is marked as planned. Validating real responses against the schemas starts with the first
   real endpoints, in the [blocklists plan](2026-12-31-003-connect-blocklists.md), with the validator in
   a test module of its own.
7. **UI.** `src/api/client.ts`: one typed `request` function over the generated `paths` type. It adds
   the headers, unwraps the envelope and throws the existing `ApiError`. No page is switched to it
   here. Each page moves when its area exists on the server.
8. **API reference page.** Our own viewer, as the page `/api-reference` of the web UI in
   `ui/svelte/src/pages/api/`, loaded only when it is opened. It starts from the prototype, after a
   review. It lists the operations by tag with a search, and shows parameters, bodies, responses and
   schemas. A console sends a request with the session of whoever is signed in, and fills in the
   `Idempotency-Key`. In development it reads the checked-in bundle, like the other pages read example
   data, and from the server it reads `/api/v1/openapi.json`. A test fails if the description uses a
   schema keyword that the page does not show. Playwright tests cover the page.
9. **Document and measure.** A page in `docs/dev-doc/` on how to change the API: edit the YAML, run
   `make api`, write the handler. `app/README.md` names the new path. Record what the description adds
   to the linux/arm64 binary and what the page adds to the built UI.

Checks at the end: `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `make api-check`,
`npm run check` and the Playwright tests.

## Decisions needed

1. **How much to describe now.** Recommended: the whole of RFC 0008, with each operation that the
   server does not have yet marked `x-status: planned` and said to be so in its summary. The UI can
   then be typed against all of it, and the RFC's shapes are tested by writing them down. The
   alternative is to describe each area only when it is built, which is less work now and never shows
   an endpoint that does not answer.
2. **Methods for the UI.** Recommended: the hand-written `request` function of step 7, about 60 lines
   and no dependency at run time. The alternative is `openapi-fetch`, a small library that does the
   same. For Go, generating a server interface was measured at 189 KB and three modules, so handlers
   stay by hand.
3. **Field names.** Recommended: `snake_case` in JSON, as RFC 0008 writes `accept_shrink`. The UI's
   own types use `camelCase`, so each file in `src/api/` converts when it is connected.

The description also fixes the envelope as the RFC proposes it, with `c.p` and `c.s`. RFC 0008's open
question 5, whether to spell those keys out, should be answered before step 2, because every operation
repeats them.

## The page that shows the description

Decided on 2026-12-31: we build our own, as step 8, and the server serves only the JSON. No third-party
viewer is embedded.

The [comparison of viewers](../agent-research/2026-12-31-007-openapi-viewer-cost.md) measured what each
choice adds to the binary: Swagger UI 517 KB, the other embeddable viewers 210 KB to 1.4 MB, and a
viewer of our own about 8 KB with a request console. Ours also works under the UI's strict
`Content-Security-Policy`, uses the session and fills in the `Idempotency-Key`. Swagger UI is the
fallback if that code proves a burden.

What to know before step 8:

- The prototype is about 620 lines, and the comparison estimates 900 to 1,100 with tests. The agent that
  compared the viewers also wrote it, so it is reviewed before it is built on. It is not in the
  repository yet.
- The page shows only part of JSON Schema. The description keeps to that part, which the test of step 8
  enforces.
- The server does not serve the web UI yet. Until it does, the page is reached through the UI's
  development server, like every other page.
- Whether the page may be read without signing in is open. It matters once there is signing in.

## Not part of this

Any endpoint under `/api/v1` other than the description itself, signing in, switching UI pages from
example data to requests, validating responses against the schemas, CI, and embedding the web UI in the
server.

## Differences found

None yet. Filled in during step 3.
