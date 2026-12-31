# What Huma, Fuego and oapi-codegen cost compared with a hand-written API

- Date: 2026-12-31
- Related: [RFC 0008](../rfc/0008-api-design.md), [RFC 0002](../rfc/0002-product-requirements.md),
  [dependency binary size](2026-12-29-002-dependency-binary-size.md),
  [DNS library and storage](2026-12-26-001-dns-library-and-storage.md)

## Question

The server needs a JSON API and an OpenAPI description of it. The description can be written by hand,
with handlers on `net/http`, or generated from Go code by a framework. What do
[Huma](https://huma.rocks) and [Fuego](https://github.com/go-fuego/fuego) add in binary size and
dependencies, and what do they give in return? Can [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)
generate Go types from a hand-written description without adding a dependency?

## Conclusions

- A hand-written API with its description embedded adds 0.12 MB to the current program and no modules.
  Huma adds 0.86 MB and one module. Fuego adds 7.36 MB and 16 modules.
- Huma is affordable. It costs 0.74 MB more than writing by hand, about 8% of the current program, and
  its description was correct once the union types were described by hand. Idle memory rose by about
  1 MB.
- Fuego is not a good fit. It adds 80% to the current program, each endpoint adds about 66 KB more,
  and its description had errors that need workarounds.
- Neither framework gets smaller by turning features off. The code stays linked.
- oapi-codegen in models-only mode adds nothing at runtime if the union types are left out of
  generation and written by hand. With them, the generated file imports `oapi-codegen/runtime`, which
  adds 20 KB and three modules.

Recommendation (a judgement, not a decision): write the description and the handlers by hand, and
check in tests that they agree. That check is the main thing a framework would provide, and this trial
did not build it. If keeping the two in step proves to be a burden, choose Huma, not Fuego.
oapi-codegen for the plain types is optional: it saved about 60 lines here.

## Method

The same mock API was built once for each approach. It is a slice of RFC 0008 with nine operations:
list, read, write and delete records, list and write client groups, list and write settings, and
`POST /dns/lookup`. It has the envelope, the error format, a bearer token, a required
`Idempotency-Key`, an `ETag`, paging and validation. An answer is a union chosen by `action`, and a
client is either a group or a prefix. Data is in memory.

A script sent 43 requests, valid and invalid, to each variant and compared status, error code, the
paths of the reported problems, and the body. The remaining differences are listed below.

- Go 1.27.5, `CGO_ENABLED=0`, `-trimpath -ldflags='-s -w'`. MB means 10^6 bytes and KB 10^3
- Huma v2.41.0 with its `net/http` adapter, Fuego v0.21.0, oapi-codegen v2.9.0 with runtime v1.11.0
- "Adds" is the sum of the sections that take up space in the linux/arm64 file, because file sizes
  grow in steps of 64 KB
- Each approach was also mounted in a copy of the real program (commit `912c361`), which already links
  much of what a framework needs
- Memory: `linux/arm64` in Docker, 4 CPUs, `GOMAXPROCS=4`, median of 7 runs after one warm-up round.
  The load was 10,000 requests on 8 connections, one in six of them invalid
- The machine is an Apple M4 Pro, not a Raspberry Pi, and it was busy, so timings are rough

"Trimmed" turns off everything optional. For Huma: the docs page, the schema routes and the `$schema`
field. For Fuego: the docs page, request log, timing headers, other response formats, and the copy of
the description that it writes to disk.

The trial code was not kept in the repository.

## Measured

### Binary size

The mock API alone:

| Variant | linux/arm64 | linux/arm (v7) | darwin/arm64 | gzip, arm64 | Adds | Modules linked |
| --- | --- | --- | --- | --- | --- | --- |
| 1. `net/http`, no description | 6.23 MB | 6.68 MB | 6.39 MB | 2.61 MB | | 0 |
| 2. Hand-written description | 6.29 MB | 6.68 MB | 6.41 MB | 2.61 MB | 14 KB | 0 |
| 3. oapi-codegen models, unions by hand | 6.29 MB | 6.68 MB | 6.41 MB | 2.61 MB | 16 KB | 0 |
| 3. oapi-codegen models, unions generated | 6.36 MB | 6.68 MB | 6.44 MB | 2.62 MB | 36 KB | 3 |
| 4. Huma, default or trimmed | 7.27 MB | 7.73 MB | 7.44 MB | 2.99 MB | 1,000 KB | 1 |
| 4. Huma with CBOR | 7.60 MB | 8.06 MB | 7.82 MB | 3.13 MB | 1,371 KB | 3 |
| 5. Fuego, default or trimmed | 13.96 MB | 14.42 MB | 14.30 MB | 5.25 MB | 7,646 KB | 18 |
| 6. oapi-codegen server interface | 6.49 MB | 6.88 MB | 6.59 MB | 2.67 MB | 189 KB | 3 |

Subtract 14 KB for the increase over the hand-written description.

Mounted in the real program:

| Program | linux/arm64 | linux/arm (v7) | Adds | Modules linked |
| --- | --- | --- | --- | --- |
| As it is | 9.11 MB | 9.63 MB | | 9 |
| With the hand-written API | 9.31 MB | 9.70 MB | 122 KB | 9 |
| With Huma, trimmed | 10.03 MB | 10.49 MB | 858 KB | 10 |
| With Fuego, trimmed | 16.52 MB | 17.04 MB | 7,360 KB | 25 |

Fifty more endpoints, each pair with its own type, added 2.2 KB each by hand, 4.2 KB with Huma and
66 KB with Fuego. The hand-written figure leaves out the text of the description, about 1.5 KB for
each operation here.

### What the increase is made of

From [go-size-analyzer](https://github.com/Zxilly/go-size-analyzer) v1.16.0 on linux/arm64 builds with
symbols. The figures are approximate.

- **Huma**, about 1.1 MB: Huma itself 0.51 MB, `regexp` 0.17 MB, Unicode tables 0.08 MB, `html`
  0.06 MB, then small amounts of `reflect`, `net/mail` and `mime/multipart`, and runtime tables.
- **Fuego**, about 8.5 MB, half of it other modules:

| Part | Size |
| --- | --- |
| Fuego itself, including a copy of its code for each route's types | 1.18 MB |
| `getkin/kin-openapi`, which builds the description | 0.85 MB |
| Two YAML libraries | 0.63 MB |
| `text/template` and `html/template` | 0.45 MB |
| `golang.org/x/text` | 0.42 MB |
| `go-playground/validator` | 0.40 MB |
| `santhosh-tekuri/jsonschema` | 0.35 MB |
| `gabriel-vasile/mimetype` | 0.25 MB |
| `database/sql`, `encoding/xml`, a JWT library | 0.41 MB |

- **Unused methods.** Fuego links `html/template` and `validator`, which look up methods by names
  known only at run time. The linker must then keep every exported method in the program. Forcing the
  same thing in the real program with the hand-written API added 2.26 MB. Huma does not cause this:
  its one such lookup uses a fixed name.
- **Docs page.** Neither framework embeds one. Both serve a small HTML page that loads Stoplight
  Elements from unpkg.com, so it does not work without internet access.

### Dependencies

| | Huma | Fuego | oapi-codegen runtime |
| --- | --- | --- | --- |
| Modules required in `go.mod` | 3 | 18 | 3 |
| Modules in the whole graph | 64 | 37 | 13 |
| Packages linked beyond the hand-written variant | 11 | 63 | 9 |
| Licence | MIT | MIT | Apache-2.0 |
| Latest version | 2026-11-17 | 2026-09-15 | 2026-12-30 |
| Open issues, without pull requests | 83 | 13 | 5, with pull requests |
| Commits in 2026, most active people | 58, 10 | 39, 14 | not checked |

- The graph of Huma is large because its repository has adapters for many routers. None of them is
  linked.
- Fuego's trial also imports `kin-openapi` and `validator` directly (both MIT), because custom schemas
  and error messages need them.
- Fuego v0.21.0 requires `mimetype` v1.4.15, which its author has retracted because crafted files
  make it very slow (GHSA-jjmc-jx7j-hp68). A newer version can be required by hand. The trial did not.
- Fuego is still at v0. Its last release on GitHub is v0.18.0, and later versions are only tags.
- In both projects one person made by far the most commits this year, not counting bots. In Huma it is
  no longer the original author.

### oapi-codegen: what needs a runtime import

The generator runs from its own module and does not appear in the server's `go.mod`.

| In the description | Import outside the standard library |
| --- | --- |
| Plain objects, enums, maps, `allOf`, nullable strings, `date-time`, `byte`, `ipv4`, `uri` | None |
| `format` of `uuid`, `date`, `email` or `binary` | `oapi-codegen/runtime/types` |
| `oneOf` or `anyOf` of several types | `oapi-codegen/runtime` |
| An object with named fields and typed `additionalProperties` | `oapi-codegen/runtime` |
| Generating a server interface | `oapi-codegen/runtime` |

`exclude-schemas` leaves chosen types to be written by hand without changing the description. The trial
used it for the answer, the client and the record body. It does not generate validation, apart from a
`Valid` method on enums. A required number cannot be told from a missing one: the variant with
generated bodies accepted a record without a TTL as TTL 0.

### Memory, startup and request cost

| Variant | Idle, MB | After load, MB | First answer, ms |
| --- | --- | --- | --- |
| `net/http`, no description | 12.0 (11.9 to 12.0) | 17.2 (17.0 to 17.5) | 5.4 (4.2 to 14.2) |
| Hand-written description | 9.9 (9.9 to 9.9) | 15.3 (15.2 to 15.7) | 6.0 (3.9 to 11.2) |
| oapi-codegen models | 9.9 (7.8 to 9.9) | 15.1 (14.7 to 15.6) | 5.0 (3.9 to 20.0) |
| Huma, default | 11.0 (11.0 to 13.1) | 16.6 (16.3 to 18.8) | 4.5 (4.1 to 17.5) |
| Huma, trimmed | 11.0 (11.0 to 13.1) | 16.9 (16.0 to 19.0) | 7.2 (4.1 to 19.8) |
| Fuego, default | 22.6 (20.6 to 22.7) | 23.3 (22.7 to 24.9) | 8.8 (6.7 to 17.7) |
| Fuego, trimmed | 21.4 (19.3 to 22.3) | 22.8 (21.8 to 24.9) | 11.2 (7.6 to 34.6) |

- Memory moves in steps of about 2 MB, so only Fuego's extra 11 to 13 MB when idle is a clear
  difference. The variant without a description is not really larger than the one with it.
- Serving the description once added about 2 MB to Huma, which builds the JSON on the first request.
- Building the handlers took about 0.1 ms by hand, 0.4 ms with Huma and 1.8 ms with Fuego. Startup time
  does not decide this.

Median of 10 benchmark runs, with the fastest run in brackets:

| Variant | GET a record | Allocations | PUT a record | Allocations |
| --- | --- | --- | --- | --- |
| Hand-written | 3.4 µs (2.6) | 38 | 6.4 µs (5.1) | 91 |
| Huma, trimmed | 4.1 µs (3.0) | 38 | 16.4 µs (9.8) | 126 |
| Fuego, trimmed | 5.5 µs (3.8) | 40 | 14.7 µs (8.5) | 131 |

RFC 0008 does not aim beyond about 100 requests per second, so none of this matters.

### The OpenAPI output

All are OpenAPI 3.1.0. Checked with Redocly CLI 2.99.0, with `openapi-typescript` 7.13.0, and by
compiling a small TypeScript file that uses the types. Huma also serves a 3.0 version.

| | Hand-written | Huma | Fuego |
| --- | --- | --- | --- |
| Union types | As written | A flat object, unless described by hand (30 to 40 lines) | The same |
| Envelope | Repeated for each operation | Correct, from a generic type | Lists marked as possibly `null` |
| Error body | As written | Correct, from one replaced function | Correct, after replacing the defaults |
| `Idempotency-Key` | As written | Correct, with its length limits | Required, but without limits |
| Bearer token | As written | Correct, two lines | Correct, two lines |
| Limits on values | As written | Correct | List sizes missing, `limit` has no bounds, enum on a list put on the list itself |
| Linter errors | 0 | 0 | 5 |
| TypeScript | Usable | Usable | Three errors in the test file |

- Both framework variants also failed one linter rule because the trial set no server address. That is
  not counted above.
- Fuego's five errors are four for the misplaced enum and one for `nullable`, a keyword of OpenAPI 3.0.
  It also adds an `Accept` header to every operation, and a tag made from the path.
- Huma named the schema of an empty `struct{}` with a space and braces, which is not valid. A named
  empty type avoids it.
- oapi-codegen refused the first hand-written description, because a response and a schema had the same
  name.

### Code size and ergonomics

Lines without comments and blank lines, apart from the 207 lines that all variants share:

| Variant | Go by hand | Description by hand | Generated Go |
| --- | --- | --- | --- |
| No description | 350 | | |
| Hand-written | 361 | 380 | |
| oapi-codegen models, unions by hand | 300 | 380 | 146 |
| Huma | 311 | | |
| Fuego | 364 | | |

- **By hand:** every limit is written twice, in the description and in the checks. Nothing in the trial
  would notice if they drifted apart. Error messages and paths are exactly as wanted.
- **Huma:** struct tags give both the validation and the description. It runs on the standard router,
  and ordinary middleware works around it. Handlers take a context and a struct and return a struct, so
  they hardly mention Huma, but the tags, registration, errors and custom schemas do. The error format
  is replaced through a global variable. A failed union is reported at `answers[0]` instead of
  `answers[0].action`, and a missing field at its parent.
- **A trap in Huma:** a shared struct for path or header fields was silently ignored when its type name
  started with a lower-case letter, with no warning. The required `Idempotency-Key` was then not
  checked, and path parameters were missing from the description. The comparison script found both. The
  linter found only the path parameters.
- **Fuego:** it also uses the standard router and ordinary middleware. Every handler takes a Fuego
  context, so the code is tied to it. Body rules come from `validator` tags, while path, query and
  header limits had to be checked by hand. A client with neither or both of group and prefix is
  reported as two problems instead of one. A required number must be a pointer, or 0 is refused.

## Inferred

- With around 100 operations, Fuego would add about 6 MB more than measured here, and Huma about
  0.4 MB.
- The current program with Fuego and SQLite (4.26 MB in earlier research) would be about 20.8 MB, above
  the 20 MB target in RFC 0002, before the web UI. With Huma it would be about 14.3 MB.
- A test can catch drift in a hand-written description by sending requests and validating the answers
  against it. A validator used only for that can live in a separate test module, so that it stays out
  of the server's `go.mod`.
- Leaving Huma later would mean rewriting registration, validation and errors, but not the handlers'
  logic.

## Not verified

- Anything on a Raspberry Pi. The linux/arm binaries were built but not run.
- The cost of the test that would keep a hand-written description correct.
- Streaming, `If-Match`, `X-Host` and session cookies, which the mock API leaves out.
- Whether the docs pages render, and generated clients in languages other than TypeScript.
- Memory over long periods.

## Sources

- [Huma](https://github.com/danielgtaylor/huma) v2.41.0, and its source for the default settings
- [Fuego](https://github.com/go-fuego/fuego) v0.21.0, and its source for the default settings
- [kin-openapi](https://github.com/getkin/kin-openapi) v0.149.0 and
  [validator](https://github.com/go-playground/validator) v10.30.4, as Fuego requires them
- [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) v2.9.0 and its
  [runtime](https://github.com/oapi-codegen/runtime) v1.11.0
- [mimetype](https://github.com/gabriel-vasile/mimetype), whose `go.mod` gives the reason for the
  retraction
- [Redocly CLI](https://github.com/Redocly/redocly-cli) 2.99.0,
  [openapi-typescript](https://github.com/openapi-ts/openapi-typescript) 7.13.0, TypeScript 7.1.2
- Maintenance figures: the GitHub API and the Go module proxy, on 2026-12-31
