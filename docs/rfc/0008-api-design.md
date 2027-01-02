# 0008: Core API design

- Status: Draft
- Author: TBD
- Date: 2026-12-26

## Summary

minidns exposes one HTTP API with JSON bodies under `/api/v1/`. The UI uses it and nothing else. Every
response has the same envelope, which says which node handled the request. A request header chooses
whether the primary, the receiving node or a named node serves it.

## Motivation

The envelope and the routing header affect every client, so they must be fixed before the first
endpoint ships. A single node is a cluster of one and uses the same API, so that nothing changes for
clients when a second node is added.

## Proposal

### Life of a request

```mermaid
flowchart LR
    c["Client"] --> n["Any node"]
    n --> r{"X-Host says<br/>another node?"}
    r -- "no" --> auth
    r -- "yes" --> relay["Relay over the<br/>cluster link"] --> auth
    subgraph target["Node that serves the request"]
        auth["Check session<br/>or token"] --> role["Check role"] --> idem["Check Idempotency-Key<br/>and If-Match"] --> act["Read, or validate<br/>and commit"]
    end
    act --> env["Envelope:<br/>c.p = serving node<br/>c.s = node the client reached"]
    env --> c
```

### Paths

```
/api/v1/<area>/<collection>[/<id>[/<sub-collection>[/<id>]]]
```

- Plural nouns, lower case, hyphens between words.
- `GET` reads, `POST` creates, `PUT` replaces, `PATCH` changes some fields and `DELETE` removes.
- Actions that are not a change to one resource are `POST` to a verb under it, such as
  `POST /api/v1/dns/blocklists/{id}/refresh`.
- An item is addressed by its natural key wherever it has one: a zone by its name, a client group by
  its key, a user by name, a setting by its key. [0006](0006-clustering-data.md) explains why. Other
  IDs are opaque strings chosen by the server.
- The version in the path changes only for incompatible changes. New fields and endpoints are added
  within `v1`, and clients ignore fields they do not know.

| Area | Endpoints |
| --- | --- |
| Setup | `GET /setup`, `POST /setup`, `POST /setup/join` |
| Session | `POST /auth/login`, `POST /auth/logout`, `GET /auth/me`, `PUT /auth/password` |
| Zones | `/dns/zones`, `/dns/zones/{zone}` |
| Names | `/dns/zones/{zone}/names`, `/dns/zones/{zone}/names/{name}` |
| Records | `/dns/records`, `/dns/records/{name}/{type}` |
| Clients | `/dns/client-groups`, `/dns/client-groups/{key}`, `GET /dns/clients/recent` |
| Upstreams | `/dns/upstreams`, `/dns/upstream-groups`, `POST /dns/upstreams/test` |
| Routing | `/dns/routing-rules` |
| Blocking | `/dns/blocklists`, `/dns/blocklists/{id}`, `/dns/blocklists/{id}/refresh`, `GET /dns/blocklists/suggested`, `/dns/filters`, `/dns/blocking/pause` |
| Diagnosis | `POST /dns/lookup` |
| Settings | `/config`, `/config/{key}`, `/config/{key}/nodes/{node}` |
| Cluster | `/cluster`, `/cluster/nodes`, `/cluster/nodes/{id}`, `POST /cluster/joinable`, `/cluster/joins/{id}`, `/cluster/set-aside`, `POST /cluster/set-aside/{id}/apply`, `POST /cluster/set-aside/{id}/discard` |
| Health | `/health`, `/cluster/health`, `GET /safe-mode`, `POST /safe-mode/leave` |
| Observation | `/stats`, `/querylog`, `/cluster/stats`, `/cluster/querylog` |
| Administration | `/users`, `/users/{name}`, `/tokens`, `/audit`, `/changesets`, `POST /changesets/{id}/revert` |
| Backup | `GET /export`, `POST /import` |

All paths above are under `/api/v1`. `GET /healthz` and `GET /metrics` are outside it
and described in [0007](0007-cluster-health.md).

Some endpoints deserve a note:

- **Names.** `PUT /dns/zones/{zone}/names/{name}` writes every record of one name in one changeset.
  The body states the answers once, each with its clients and with values for one or more types, and
  the server writes the records, as described in [0010](0010-dns-engine.md). It may also define new
  client groups, which are created in the same changeset. `GET` returns the same shape, with the
  fallback that applies to clients no answer matches. `{name}` is the full name, as everywhere in
  the API: `nas.home.example.com`, the zone's own name, or `*.home.example.com`. `{zone}` must be
  the zone that the name falls under. If a more specific zone exists, the request is refused and
  the error gives the right path.
- **Lookup.** `POST /dns/lookup` takes a name, one or more types, one or more client addresses,
  optionally a draft of unsaved changes, and whether to ask the upstream. For each client it returns
  the address as normalised, the client groups it matched in order of closeness, the outcome, and
  each step of the pipeline with the rule that decided it and the entries that lost to it. A name
  that a list blocks comes with the list and the matching entry. With a draft, it also returns the
  warnings that saving the draft would. It changes nothing. It is answered by the node that
  received it unless `X-Host` names another node.
- **Client groups.** An answer of a record, a filter entry, a routing rule and a list name client
  groups by key. None of them accepts an address or a CIDR: those are written in a group only, as
  [0010](0010-dns-engine.md) explains. Two things keep that from being a detour:
  - A write that needs a group that does not exist yet may carry it. `new_client_groups` is accepted
    by the names endpoint, and by the writes of records, filter entries, routing rules and lists. The
    groups and the rule are one changeset.
  - `GET /dns/client-groups?covers=192.0.2.128/26` returns the groups that hold exactly that prefix,
    that contain it, or that overlap it, each marked as such. A form uses it to offer an existing
    group when someone types an address.

  `GET /dns/client-groups/{key}` includes `used_by`: how many records, filter entries, routing rules
  and lists name the group. `DELETE /dns/client-groups/{key}` on a group that is in use is refused
  with `in_use` and the same counts, with the number of records that would be left with no answer.
  The request says what to do with the references to go ahead:

  | Query | Effect |
  | --- | --- |
  | `?references=remove` | Delete the group and remove what names it |
  | `?references=move&to={key}` | Delete the group, and name the other group in its place |

  Either is one change, and one revert undoes it. A script that sends a plain `DELETE` can
  therefore never remove rules by accident.
- **Recent clients.** `GET /dns/clients/recent` lists addresses seen lately by a node, so that a form
  can offer them, each with when it was first and last seen and how many of its queries were
  answered and blocked. It leaves out the node's own queries. It is node-local data.
- **Settings.** `GET /config` returns, for each key, its label, type, bounds, default, scope, the
  role needed to change it and whether a change needs a restart, with the values.
- **Blocklists.** Each list reports its display name, state, progress of a download, counts of lines
  accepted, duplicated and skipped by reason, and its last error. `refresh` takes `accept_shrink`,
  to use a new version that was refused because it had shrunk too much.
- **Filters.** `/dns/filters` holds the allow and block entries added by hand. They are not called
  names, to keep them apart from the names in a zone.
- **Pausing blocking.** `PUT /dns/blocking/pause` takes a duration and returns the time at which
  blocking resumes. Sending it again replaces that time. `DELETE` resumes blocking at once, and `GET`
  says whether blocking is paused and until when. Writing needs the role `editor`. What a pause does is
  in [0010](0010-dns-engine.md).
- **Upstreams.** `POST /dns/upstreams/test` tries an upstream that has not been saved and returns
  what it answered and how fast.
- **Password.** `PUT /auth/password` lets any user change their own password, given the current one.
- **Joining.** `POST /cluster/joinable` lets this node be joined for a limited time, and needs root.
  `POST /setup/join` does the same on a fresh node, and needs the setup code. `/cluster/joins/{id}`
  reports the steps of a join in progress.
- **Changesets.** `POST /changesets/{id}/revert` writes back the values from before that changeset,
  as a new changeset, as [0007](0007-cluster-health.md) describes. It needs the role that the change
  needed. Items that a later changeset has changed are left alone and listed in the response.
- **A check before saving.** A write to an upstream, an upstream group, a routing rule or
  `dns.upstream.default` is tried first. If nothing answers, it is refused with `check_failed`, and
  `details` says what was tried. The same request with `?unchecked=true` saves it anyway.
- **Safe mode.** `GET /safe-mode` says whether the node that received the request only forwards,
  since when and after which failed starts. `POST /safe-mode/leave` starts it normally, and needs
  admin. Both are answered by the node that received them unless `X-Host` names another.
- **Starting alone.** A node that waits for the other nodes after a start refuses writes with
  `no_primary`, and `details` says that it is waiting and for how many more seconds.
  `POST /cluster/settle/skip` ends the wait on the node that received it, and needs admin.
- **Changes set aside.** `/cluster/set-aside` lists the changes that the primary could not make
  again after a split, as [0006](0006-clustering-data.md) describes: for each, the author, the node,
  the reason, the value in use and the value that was wanted. `apply` makes the change as a new,
  validated write, and can fail with `validation_failed` like any other. `discard` closes the entry.
  Both need root. The list also says which nodes still hold changes that no primary has answered for.
- **Cluster-wide observation.** `/cluster/stats` and `/cluster/querylog` ask every reachable node and
  combine the answers.
- **Setup.** See "Security" below.

### Served by the receiving node

These are always answered by the node that received them, whatever `X-Host` says, so that they work
when there is no primary: `/setup` while a node is fresh, `/auth/login`, `/auth/logout`, `/auth/me`,
`POST /cluster/joinable` and `/healthz`. `POST /dns/lookup` is answered by the receiving node by
default, and by another node if `X-Host` names one.

### Request headers

| Header | Purpose |
| --- | --- |
| `Authorization: Bearer <token>` | API token. Browsers use a session cookie instead |
| `X-Host` | Which node serves the request: `primary` (the default), `self` or a node name |
| `Idempotency-Key` | A client-chosen ID for a write, so that a retry is not applied twice |
| `If-Match` | The `ETag` of the resource being changed. The write is refused if it has changed since |
| `X-CSRF-Token` | Required on writes made with a session cookie |

`X-Host` rules are in [0005](0005-clustering-design.md). In short: reads default to the primary so
that a client reads what it wrote, `self` allows a read from the receiving node, and writes are only
ever served by the primary.

### Response headers

| Header | Purpose |
| --- | --- |
| `ETag` | The resource's version: the `seq` of the changeset that last wrote it, followed by a short digest of its stored value. The `seq` alone is not enough, because two sides of a split can both reach it with different values |
| `Retry-After` | Set with retryable errors |
| `X-Request-Id` | An ID for this request, also written to the logs of every node that handled it |

### Envelope

Every response, including errors, uses this envelope:

```json
{ "c": { "p": "node-a", "s": "node-b" }, "data": {} }
```

- `c`: cluster information
- `c.p`: processed by, the node that handled the request
- `c.s`: self, the node the client is connected to

A successful write also returns the ID of the changeset it produced, and any warnings: things that
were accepted but are probably not what was meant, such as an answer that can never be used.

```json
{ "c": { "p": "node-a", "s": "node-b" }, "data": {}, "changeset": "cs-42", "warnings": [] }
```

On a single node `p` and `s` are equal. The UI uses `c` to show when it is talking to a standby and
when an answer came from a node other than the primary.

Lists add paging next to `data`:

```json
{ "c": { "p": "node-a", "s": "node-a" }, "data": [], "page": { "next": "<cursor>" } }
```

Requests for data from every node, such as cluster-wide statistics, are fanned out by the node that
serves them. It uses a short timeout, and the response lists the nodes that did not answer, so partial
totals are never shown as complete:

```json
{ "c": { "p": "node-a", "s": "node-a" }, "data": {}, "missing": ["node-c"] }
```

### Errors

```json
{
  "c": { "p": "node-b", "s": "node-b" },
  "error": {
    "code": "no_primary",
    "message": "The cluster is choosing a primary. Try again in a few seconds.",
    "retryable": true,
    "details": {}
  }
}
```

- `code` is stable and meant for programs. `message` is meant for people and may change.
- For `validation_failed`, `details` lists each problem with the path of the field it concerns, so
  that a form can show it in place.
- For `in_use`, `details` lists what depends on the item, so that a dialog can name it, and how the
  request can be sent again to deal with it.
- `retryable` says whether the same request may succeed later without any change.

| Status | Codes |
| --- | --- |
| 400 | `invalid_request`, `validation_failed` |
| 401 | `unauthenticated` |
| 403 | `forbidden` |
| 404 | `not_found`, `unknown_node` |
| 409 | `write_requires_primary`, `in_use`, `check_failed` |
| 412 | `version_mismatch` |
| 413 | `too_large` |
| 429 | `rate_limited` |
| 503 | `no_primary`, `handover`, `node_unreachable`, `halted` |

Refusals that come from the cluster's state always say which condition holds and what clears it.

### Limits

- Request bodies are limited to 512 KiB by default, so that a routed request always fits in one
  frame between nodes. Larger imports are streamed.
- One changeset holds at most 1,000 items. A request that changes more, which is an import or a
  delete of a client group that thousands of records name, is written as several changesets, as in
  [0006](0006-clustering-data.md). The primary commits them together, so the request still succeeds
  or fails as a whole, and the audit page shows them as one.
- A record has at most 32 answers.
- Logins are rate limited per address and per user. The limit is kept by each node, so a cluster
  allows that many attempts on each node.
- The API is not designed for more than about 100 requests per second.

### Security

- **A fresh node.** Until the root user exists, the API serves only `/setup` and `/healthz`. The
  node prints a one-time setup code to its log and console at start. `POST /setup` needs that
  code, so the first person to reach the port cannot claim the node. It answers with a session, so
  the new root user does not have to log in straight away. The code is void once the node is set up
  or has joined a cluster. It is called a code and not a token, to keep it apart from API tokens.
- **Host and Origin.** Requests whose `Host` header is not one of the node's own addresses,
  `localhost`, the system's host name, that name with `.local`, or a configured name are refused.
  The page that refuses names the static setting that adds a name, which a name behind a reverse
  proxy needs. So are writes whose `Origin` is a different site. This stops a web
  page that a user happens to visit from reaching the API through DNS rebinding.
- **Tokens** act with the role they were given or their user's current role, whichever is lower,
  checked on every request.
- **Export.** `GET /export` leaves out session signing keys, password hashes, token hashes and
  cluster members unless root asks for them. `POST /import` of users or members needs root.
  Otherwise an admin could make themselves root by importing one.

### Stability

The envelope, the error format, `X-Host` and the meaning of the status codes are fixed from the first
release. Endpoints may be marked experimental until the phase that completes them.

## Alternatives

- **gRPC or GraphQL.** Both add dependencies and tooling for an API with a few dozen endpoints and one
  main client.
- **Redirect to the primary** instead of routing. The primary may not be reachable from the client,
  and a browser would need to log in again on a different origin.
- **Routing by query parameter or path**, such as `/api/v1/nodes/{name}/stats`. Workable, but it
  splits the same resource across two paths. A header keeps paths the same for one node and for many.
- **No envelope**, with cluster information in headers. Simpler bodies, but headers are easy to lose
  in proxies and logs, and errors would need a second convention.

## Open questions

1. Is `X-Host` the right name? See [0005](0005-clustering-design.md).
2. Should responses repeat `c.p` and `c.s` as headers for clients that discard the body on errors?
3. Should there be a streaming endpoint for the live query log and health changes, and if so,
   server-sent events or WebSocket? Server-sent events need nothing beyond the standard library.
4. Should the API be described in an OpenAPI document that is checked in tests?
5. Should the one-letter envelope keys be spelled out, as `cluster`, `processed_by` and `self`?
6. Should writes to a single record that leave a name's records disagreeing be refused, instead of
   accepted with a warning as proposed?
