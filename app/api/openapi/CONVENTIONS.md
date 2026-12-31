# How the description is written

`openapi.yaml` has what every operation shares, and lists every path. Each area has a file of its own beside it, such as
`blocking.yaml`, with two maps: `paths` and `schemas`. `make api` puts them together.

## An area file

```yaml
paths:
  blocklist:                       # A key of our own, not the path. openapi.yaml gives it its path.
    parameters:
      - $ref: '#/parameters/BlocklistID'
    get:
      operationId: getBlocklist
      ...
parameters:                        # Only for path and query parameters that several operations of the area share.
  BlocklistID: ...
schemas:
  Blocklist: ...
```

`openapi.yaml` then has:

```yaml
  /dns/blocklists/{id}:
    $ref: 'blocking.yaml#/paths/blocklist'
```

- Refer to a type of the same file as `#/schemas/Blocklist`, and to a shared one as
  `openapi.yaml#/components/schemas/Client`. Do not refer to the file of another area: if two areas need a type, it
  belongs in `openapi.yaml`.
- The name of a schema must be unique in the whole description, so start it with the thing that it describes:
  `Blocklist`, `BlocklistState`, `BlocklistWrite`.

## Operations

- `operationId` is a verb and a noun in camel case: `listBlocklists`, `getBlocklist`, `createBlocklist`,
  `replaceBlocklist`, `updateBlocklist` for `PATCH`, `deleteBlocklist`, and the verb itself for an action, such as
  `refreshBlocklist`.
- One tag, the name of the area.
- `summary` is a few words without a full stop. `description` says what a reader cannot guess: what the operation
  does to other things, which role it needs, which node answers it.
- An operation that the server does not have yet has `x-status: planned`.
- An operation that needs no signing in has `security: []`.
- Every operation takes `X-Host`, unless RFC 0008 says that the receiving node always answers it.
- A write (`POST`, `PUT`, `PATCH`, `DELETE`) takes `Idempotency-Key` and `X-CSRF-Token`. If it changes one item that
  has an `ETag`, it also takes `If-Match`, and the `GET` of that item answers with the `ETag` header.
- A `POST` that changes no configuration is not a write, and takes neither: signing in and out, a lookup, the test of
  an upstream and the preview of a resolution.
- A list takes `cursor` and `limit`, unless it is always short, such as the users.

## Answers

Every answer is wrapped. A success is always `200`, and its schema is one of the four envelopes with what `data` holds:

```yaml
        '200':
          description: The blocklist.
          headers:
            ETag:
              $ref: 'openapi.yaml#/components/headers/ETag'
          content:
            application/json:
              schema:
                allOf:
                  - $ref: 'openapi.yaml#/components/schemas/Envelope'
                  - type: object
                    properties:
                      data:
                        $ref: '#/schemas/Blocklist'
```

| Operation | Envelope | `data` |
| --- | --- | --- |
| Read one thing | `Envelope` | The thing |
| Read a list | `ListEnvelope` | An array of the things, with `maxItems` |
| Write | `WriteEnvelope` | The thing as it is now, or `Empty` after a delete or an action with nothing to say |
| Read from every node | `FanOutEnvelope` | The combined answer |

An action that changes no configuration, such as a lookup or a test, answers with `Envelope`.

Errors are the shared responses, and each operation lists those that it can give:

| Status | Response | For |
| --- | --- | --- |
| 400 | `BadRequest` | Every operation with a body, a query or a path parameter |
| 401 | `Unauthenticated` | Everything but public operations |
| 403 | `Forbidden` | Everything but public operations |
| 404 | `NotFound` | Everything: an item that is not there, or a node that `X-Host` names |
| 409 | `Conflict` | Writes |
| 412 | `VersionMismatch` | Writes that take `If-Match` |
| 413 | `TooLarge` | Operations with a body |
| 429 | `RateLimited` | Signing in, and whatever else is limited |
| 503 | `Unavailable` | Everything that `X-Host` can send to another node |

## Types

- Field names are in `snake_case`. A field that says yes or no starts with `is_` or `has_`.
- A time is `openapi.yaml#/components/schemas/Time` and its name ends in `_at`. A length of time is `Seconds`.
- What is sent and what is returned are two types when they differ: `BlocklistWrite` has what a client may set, and
  `Blocklist` adds what the server knows. Do not use `readOnly`.
- Every text has a `maxLength`, every list a `maxItems`, and every number a `minimum` and a `maximum`, unless nothing
  sensible can be said. The body of a request has to fit in 512 KiB.
- Every object lists what is `required`. A field that can be empty is left out of `required`, or has
  `type: [string, 'null']` if the client must be able to clear it.
- A type that is one of several shapes is a `oneOf` with a `discriminator` on a field named `kind`, in which each shape
  gives `kind` as a `const`. See `Client` in `openapi.yaml`.
- Give `examples` where the value is not obvious. Use only the reserved names and addresses: `example.com`,
  `192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24` and `2001:db8::/32`.
- Use only what the reference page shows. `docs/dev-doc/API_DESCRIPTION.md` lists it: no `anyOf`, no `not`, no
  `readOnly`, and no more than one `oneOf` in an `allOf`.

## Where the shapes come from

The RFCs say what exists, `app/sql-schema.sql` says what is stored, and the types of the web UI in
`ui/svelte/src/api/` say what the pages need. Where they disagree, the RFC and the schema win, and the difference is
noted in the plan.
