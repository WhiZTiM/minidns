# Describe the API in OpenAPI, generate types from it, and serve it

Status: in progress. Done: the description of the whole of RFC 0008 (steps 2 and 3), `make api`, the handler, the
test that routes and description agree, and the API reference page (steps 5, 6 and 8). Left: the ADR, generating the
types, the client of the UI and measuring (steps 1, 4, 7 and 9), and bringing the description back in line with the
RFCs (step 10), which comes before step 4. [Differences found](#differences-found) lists what writing the description
brought up, and what a maintainer has to decide.

2027-01-02: the RFCs changed after the description was written. It still has the old cluster data, safe mode and
client rules. [Step 10](#bring-the-description-back-in-line) says what to change.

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
8. **API reference page.** Our own viewer, as the page `/api-docs` of the web UI in
   `ui/svelte/src/pages/api/`, loaded only when it is opened. It starts from the prototype, after a
   review. It lists the operations by tag with a search, and shows parameters, bodies, responses and
   schemas. A console sends a request with the session of whoever is signed in, and fills in the
   `Idempotency-Key`. In development it reads the checked-in bundle, like the other pages read example
   data, and from the server it reads `/api/v1/openapi.json`. A test fails if the description uses a
   schema keyword that the page does not show. Playwright tests cover the page.
9. **Document and measure.** A page in `docs/dev-doc/` on how to change the API: edit the YAML, run
   `make api`, write the handler. `app/README.md` names the new path. Record what the description adds
   to the linux/arm64 binary and what the page adds to the built UI.
10. **Bring the description back in line** with the RFCs as changed on 2027-01-02, as the
    [next section](#bring-the-description-back-in-line) lists. Do this before step 4, so that no types are
    generated for operations that no longer exist.

Checks at the end: `gofmt -l .`, `go vet ./...`, `go test -race ./...`, `make api-check`,
`npm run check` and the Playwright tests.

## Bring the description back in line

Added on 2027-01-02, for step 10. The files are in `app/api/openapi/`. Afterwards `make api` renews the bundle.

- **`cluster.yaml`, set-aside changes.** Remove `/cluster/merge`, `/cluster/conflicts` with `/preview`, `/resolve` and
  `/export`, and `/cluster/merge-reports`, with their schemas. Add `GET /cluster/set-aside`,
  `POST /cluster/set-aside/{id}/apply` and `POST /cluster/set-aside/{id}/discard`. The list also says which nodes still
  hold changes that no primary has answered for. See [RFC 0006](../rfc/0006-clustering-data.md).
- **`cluster.yaml`, state.** Remove `conflict_count`, the user who stayed root after a merge, `ClusterQuarantine`, the
  reason `quarantined`, and merging from the schemas of a join. The halting conditions are those of
  [RFC 0005](../rfc/0005-clustering-design.md): `conflicts`, `member_conflict`, `too_many_nodes` and `safe_mode`
  go, and a handover is new. A node in safe mode cannot be primary while another can.
- **`health.yaml`.** Remove probation. `GET /safe-mode` says whether the node only forwards, since when and after which
  failed starts, instead of listing reverted changes. `POST /safe-mode/leave` starts the node normally and needs admin,
  not root. Both are for one node. A failing assertion may name the changeset after which it started to fail. See
  [RFC 0007](../rfc/0007-cluster-health.md).
- **`administration.yaml`.** Remove `POST /changesets/{id}/reapply`, the state `probation` and `reapplies`. The kinds of
  a changeset are `user`, `system`, `reset`, `revert`, `replay` and `aside`. A revert needs the role that the change
  needed, with no special case for safe mode or quarantine. The changesets of one large request are shown as one and
  reverted as one.
- **`upstreams.yaml` and `settings.yaml`.** A write to an upstream, an upstream group, a routing rule or
  `dns.upstream.default` takes `?unchecked=true`, and can be refused with `check_failed`, whose `details` say what was
  tried. An import, in `backup.yaml`, is checked too, once as a whole.
- **`openapi.yaml`, error codes.** Remove `safe_mode` and `conflict_unresolved`. Add `check_failed` (409) and `handover`
  (503, retryable). The same change is due in `app/api/models/errors.go` and `app/api/errors.go`.
- **Client groups only.** Remove `ClientOfPrefix` from `openapi.yaml`, and its use in `zones.yaml` and `lookup.yaml`. An
  answer names groups, and never an address or a range. `new_client_groups` is accepted by the writes of records,
  filters, routing rules and lists too, and not only of names.
- **`clients.yaml`.** Deleting a group takes `?references=remove`, or `?references=move&to={key}`. Without it, a group
  in use is refused with `in_use`, and `details` has the counts and the number of records that would be left with no
  answer. `used_by` holds the same counts. `GET /dns/client-groups` takes `covers`. A recent client has the number of
  its queries that were answered and blocked.
- **Limits.** A record has at most 32 answers, where `zones.yaml` allows 64. A changeset holds at most 1,000 items, and
  a larger request becomes several that are committed together.
- **Settings.** `sys.profile` is a new setting for each node, and a value can come from the node's profile
  ([RFC 0004](../rfc/0004-configuration.md)).

## Decisions needed

1. **How much to describe now.** Decided on 2026-12-31: the whole of RFC 0008, with each operation that the
   server does not have yet marked `x-status: planned`.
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

The description was written on 2026-12-31 from the RFCs, `app/sql-schema.sql` and the UI's types. Where they
disagree it follows the RFCs and the schema. A schema marked PROPOSED in its description is a shape that no RFC fixes.
Notes dated 2027-01-02 say where the RFCs have since settled a point.

### To decide

1. **Conflicts.** RFC 0006 and RFC 0008 keep both sides and let root choose. The SQL schema sets the other change
   aside, as the [simpler cluster design](../agent-research/2026-12-31-006-cluster-design-simpler.md) proposes, and has
   no table for sides or merge reports. The description follows the RFCs. With the simpler design,
   `/cluster/conflicts/preview`, `/resolve`, `/export` and `POST /cluster/merge` go.
   **2027-01-02: settled.** The RFCs now have the simpler design, and the description is behind them. See step 10.
2. **Error codes.** `internal_error`, `method_not_allowed` and `unsupported_media_type` are in the description and the
   code, but not in RFC 0008. No code fits "this is the last root user".
3. **Import by an admin.** An admin's export contains users, and importing users needs root, so an admin cannot import
   their own export.
4. **Guessing the setup code.** No RFC limits attempts on `POST /setup` or `POST /setup/join`.
5. **Who reads what.** Settings need admin to read, from RFC 0009. No RFC says whether a viewer may read
   `/dns/clients/recent`. RFC 0013 contradicts itself on whether admins manage other admins. The description gives
   that to root only.
6. **Paths that RFC 0008's table lacks:** `/dns/upstreams/{key}`, `/dns/upstream-groups/{key}`,
   `/dns/routing-rules/{id}`, `/dns/filters/{id}`, `DELETE /tokens/{id}` and `PATCH /cluster`.
7. **Choices made to keep the files consistent:** `snake_case` field names, times as Unix milliseconds, the cookie
   name `minidns_session`, every success as `200`, and `PUT` on a natural key also creating the item.

### Where the UI's types differ

- **Zones.** The UI gives a zone a TTL, which no source stores. Deleting a zone deletes its names in the UI, moves them
  to the parent zone in RFC 0010, and is refused in RFC 0009. TXT values are plain in the UI and quoted in the schema.
- **Upstreams.** The UI has a display name and one address; the schema has `host`, `port` and `path`, and no name. The
  UI says `tls` and `https`, the schema `dot` and `doh`. The UI puts an upstream in exactly one group, creates empty
  groups, and reports the state of all nodes in one answer.
- **Routing rules.** The UI takes several groups and addresses; RFC 0010's table and the schema take one client group.
- **Client groups.** The UI makes up a random ID; RFC 0010 has the client choose the key.
- **Blocklists.** The UI applies a list to single addresses; the RFCs allow groups only. It creates client groups while
  saving, which RFC 0008 allows for lists too since 2027-01-02. The UI has "daily or not" where the schema has an
  interval, and keeps the ID when the address changes, which is the key in the schema.
- **Settings.** `dns.block.response` defaults to `nxdomain` in the UI and to `zero_ip` in the schema and RFC 0010. The
  default of `sys.download.buffer_size` is 4 MB in RFC 0004 and 64 KiB in the schema. `querylog.viewers` is only in
  the UI.
- **Observation.** The UI opens one query by its ID, and no RFC has a path for that. Statistics for each node are
  only in `/cluster/stats`.
- **Setup and session.** The UI shows the root user's name before signing in, which a public endpoint must not. The
  UI's session has no CSRF token.
- **Cluster and health.** The UI addresses a node by name, the RFC and schema by ID. The UI shows the last sign-in of
  a user and the last use of a token, which nothing stores. Check results have three levels in the UI, and pass or
  fail with a severity in RFC 0007.
- **Calls of the UI without an endpoint:** checking prefixes that are not saved (since 2027-01-02, RFC 0008 has
  `GET /dns/client-groups?covers=` for one prefix), checking a public name, query counts
  of ungrouped devices, and the list of public resolvers.

### Types that are written more than once

Area files do not refer to each other, so these could move to `openapi.yaml`: the answers of a name (`NameAnswer` and
`LookupNameAnswer`), the item of a change (`ClusterItem`, `HealthItem`, `ChangesetItem`), the health level, and the
keys of upstreams and upstream groups.
