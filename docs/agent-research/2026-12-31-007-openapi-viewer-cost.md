# What a page that shows the API description costs, embedded or built by us

- Date: 2026-12-31
- Related: [plan for the OpenAPI description](../agent-plans/2026-12-31-005-openapi-description.md),
  [RFC 0008](../rfc/0008-api-design.md), [RFC 0002](../rfc/0002-product-requirements.md),
  [frameworks and binary size](2026-12-31-005-openapi-frameworks-binary-cost.md),
  [trial of Bits UI](2026-12-31-002-bits-ui-trial.md)

## Question

The server will serve its OpenAPI 3.1 description. What does it cost to also serve a page that shows it,
with no request to another host, using each open-source viewer that can be embedded? What would our own
viewer in the Svelte UI cost instead?

## Conclusions

- **Swagger UI adds 0.52 MB** to the linux/arm64 binary, gzipped. The guess of 0.5 MB in the plan was right.
- **The others add 0.21 to 1.42 MB.** RapiDoc and OpenAPI Explorer add about 0.23 MB, Stoplight Elements
  0.68 MB, Redoc 0.75 MB, Kong's renderer 1.33 MB and Scalar 1.42 MB.
- **Our own viewer adds 7 KB read-only and 8 KB with a request console**, on top of the UI. This was measured
  with a working prototype of about 620 lines, not estimated.
- **Size does not rule out any of them.** With SQLite, the UI and Swagger UI the binary would be about
  14 MB, under the 20 MB target.
- **All licences allow embedding** in an Apache-2.0 program, with notices. No copyleft-only part was found,
  but three bundles do not list what they contain.
- **Only Swagger UI, RapiDoc and Kagger looked right under the UI's strict Content-Security-Policy.** Redoc,
  Scalar, Elements and OpenAPI Explorer need `'unsafe-inline'` for styles. Kong's needs `'unsafe-eval'`.
- **Redoc 3 sends telemetry by default,** and asks its CDN for a logo even with telemetry off.

Recommendation (a judgement, not a decision): build our own, starting from the prototype, as a page of the
web UI that is loaded when it is opened. It is the smallest, looks like the rest, fills in the
`Idempotency-Key` and uses the session. The price is code of ours to maintain, and a description kept to the
parts of JSON Schema that it knows. If the maintainers do not want that code, embed Swagger UI. RapiDoc is
half the size, but had seven major versions in three months. Until the UI is embedded in the server, serving
only the JSON is enough.

The author of this comparison also wrote the prototype, so its result deserves a second look.

## The prototype

It is kept outside the repository, with a README, a mock server and the mock descriptions:

`/private/tmp/claude-501/s/903833687298/scratchpad/openapi-ui/own-viewer/`

**That folder is temporary.** It has to be copied somewhere durable to be kept.

## Method

Two mock descriptions in OpenAPI 3.1.0 were written after RFC 0008. The small one has the nine operations of
the earlier research and is 20 KB. It has the envelope, unions with and without a discriminator, a schema that
contains itself, types with `null`, `X-Host`, `If-Match`, a required `Idempotency-Key`, a bearer token, and a
session cookie with `X-CSRF-Token`. Redocly CLI 2.99.0 found no errors. The large one repeats it to 99
operations and 181 KB, or 8 KB gzipped. Repetition makes it compress better than the real one will.

- Packages came from npm on 2026-12-31. Their install scripts were not run
- Sizes: `gzip -9`, and `brotli -q 11`. KB means 10^3 bytes and MB 10^6
- "Adds" is the sum of the sections that take up space in the linux/arm64 file, because file sizes grow in
  steps of 64 KB. Go 1.27.5, `CGO_ENABLED=0`, `-trimpath -ldflags='-s -w'`
- Each viewer was embedded in a small `net/http` program and in a copy of the real one (commit `e4e0db8`,
  9.11 MB), raw and gzipped. The figures include about 14 KB for the handler
- Pages ran in headless Chromium from Playwright, on plain HTTP under the name `minidns.example.com`. Requests
  to other hosts were recorded and stopped
- Each was tried under the policy of the UI (`default-src 'self'; object-src 'none'; base-uri 'none';
  frame-ancestors 'none'`), then with looser ones
- Speed: the large description, Chromium slowed down 6 times on an Apple M4 Pro, median of 5 runs. Other
  work ran at the same time, so the figures are rough
- Accessibility: axe-core 4.14.1, WCAG 2.1 A and AA, on the first view only

## Measured

### Size

| Viewer | Files | Raw | gzip | brotli | Adds, raw | Adds, gzipped |
| --- | --- | --- | --- | --- | --- | --- |
| Swagger UI 5.36.0 | `swagger-ui-bundle.js`, `swagger-ui.css` | 2,012 KB | 503 KB | 391 KB | 2,025 KB | **517 KB** |
| Redoc 3.5.0 | `redoc.standalone.min.js` | 2,593 KB | 734 KB | 590 KB | 2,606 KB | **748 KB** |
| Scalar 1.89.0 | `standalone.js` | 4,905 KB | 1,409 KB | 1,120 KB | 4,918 KB | **1,423 KB** |
| RapiDoc 16.2.0 | `rapidoc-min.js` | 783 KB | 220 KB | 183 KB | 796 KB | **234 KB** |
| Stoplight Elements 9.0.30 | `web-components.min.js`, `styles.min.css` | 2,382 KB | 663 KB | 482 KB | 2,395 KB | **677 KB** |
| OpenAPI Explorer 2.4.838 | `openapi-explorer.min.js` | 755 KB | 222 KB | 170 KB | 767 KB | **236 KB** |
| Kong spec-renderer 1.120.0 | `kong-spec-renderer.web-component.umd.js`, `spec-renderer.css` | 7,078 KB | 1,318 KB | 887 KB | 7,091 KB | **1,332 KB** |
| Kagger 0.2.5 | `kagger.js`, `kagger.css` | 603 KB | 196 KB | 171 KB | 616 KB | **210 KB** |
| Ours, read-only | part of the UI | 17 KB | 7 KB | | | **7 KB** |
| Ours, with a console | part of the UI | 21 KB | 8 KB | | | **8 KB** |

- "Adds" is for the real program. In the small program the gzipped variants add 33 KB more, because it does
  not link all of `compress/gzip` yet. The raw ones are the same.
- Each viewer also needs a page of a few lines and a small script to start it, included in "Adds".
- Kagger was measured with its fonts inside the style sheet, and tried in the browser with them as files.
- Our rows are the increase over the UI, whose script and styles are 672 KB, or 195 KB gzipped.

### Requests to other hosts

| Viewer | With its defaults | With everything turned off |
| --- | --- | --- |
| Redoc | Telemetry to `otel.cloud.redocly.com`, a logo from `cdn.redoc.ly` | The logo. The security policy stops it, which leaves a gap in the footer |
| The other seven | None seen | None seen |

The test loaded each page, scrolled, clicked, waited and left it. It does not prove that no feature ever
makes a request. The Scalar bundle names its own proxy, an AI agent and other services, and Swagger UI names a
public validator.

### Content-Security-Policy

| Viewer | Under the UI's policy | What it needs |
| --- | --- | --- |
| Swagger UI | Works. One `data:` image was refused | `img-src data:` to be complete |
| RapiDoc | Works. Some inline styles and a `data:` image were refused | `'unsafe-inline'` styles and `img-src data:` to be complete |
| Kagger | Works, with its fonts as files | Nothing |
| Ours | Works | Nothing |
| Redoc | Empty page | `'unsafe-inline'` styles |
| Scalar | Text without any layout | `'unsafe-inline'` styles |
| Stoplight Elements | An icon covers most of the navigation | `'unsafe-inline'` styles |
| OpenAPI Explorer | Text without most of its styles | `'unsafe-inline'` styles |
| Kong | Does not start | `'unsafe-eval'`. Styles were not tested apart from it |

### What each one does

All of them rendered the 3.1 description without an error. The write with a body was opened in all but Kong's.

| Viewer | Requests | Missing `Idempotency-Key` | Search | Dark mode |
| --- | --- | --- | --- | --- |
| Swagger UI | Yes | Not sent | Tag or path | Stayed light. The switch is in a top bar that was not loaded |
| Redoc | No, only in the paid product | | Yes | Follows the system |
| Scalar | Yes | **Sent anyway** | Yes | Follows the system |
| RapiDoc | Yes | **Sent anyway** | Yes | Dark by default, an attribute changes it |
| Stoplight Elements | Yes | Refused | No field seen | Stayed light |
| OpenAPI Explorer | Yes | Stopped earlier, at the path | Yes | Stayed light |
| Kong | Not tested | Not tested | Not tested | Not tested |
| Kagger | Yes | Refused | Yes | Follows the system |
| Ours | Yes | Refused, and filled in to begin with | Method, path, summary, tag | Follows the UI |

- A complete write from Swagger UI arrived with bearer token, `X-CSRF-Token`, `X-Host` and
  `Idempotency-Key`. RapiDoc's bearer token and `Idempotency-Key` arrived too, tested apart.
- The browser sends the session cookie by itself. No page can set it, and RapiDoc says so.
- Swagger UI shows a union as `object | object | object | object` until it is opened, then with the titles.
- OpenAPI Explorer showed a field of type `string` or `null` as `string` only.
- Elements did not show `X-Host` among the fields of its console.
- Scalar, Elements and Redoc show their maker's name or mark on the page.

### Speed and accessibility

| Viewer | Last group shown | Memory of the page | DOM nodes | axe-core, kinds of fault |
| --- | --- | --- | --- | --- |
| Swagger UI | 2.1 s | 25 MB | 3,307 | 3: contrast, nested controls, a select without a name |
| Redoc | 0.6 s | 12 MB | 1,129 | 1: contrast |
| Scalar | 2.6 s | 23 MB | 4,203 | 1: contrast |
| RapiDoc, one long page | 3.0 s | 19 MB | 153,777 | 2: contrast, 385 fields without a label |
| Stoplight Elements | 1.0 s | 12 MB | 1,799 | 2: missing ARIA attributes, contrast |
| OpenAPI Explorer | 0.7 s | 5 MB | 4,993 | 1: contrast |
| Kong | 1.6 s | 27 MB | 3,910 | 4 |
| Kagger | 0.4 s | 6 MB | 6,651 | None |
| Ours | 0.4 s | 6 MB | 4,108 | None |

Viewers show different amounts at first, so these are not equal amounts of work. RapiDoc has other layouts
that draw one operation at a time. They were not timed.

### Maintenance and security

| Viewer | Latest version | Stable versions in 2026 | Open issues | Behind it |
| --- | --- | --- | --- | --- |
| Swagger UI | 2026-11-23 | 27 | 974 | SmartBear |
| Redoc | 2026-12-30 | 11 | 29 | Redocly, which sells a larger version |
| Scalar | 2026-12-18 | 152 | 26 | Scalar, which sells services |
| RapiDoc | 2026-12-27 | 32, seven of them major since October | 28 | One person made 854 of about 900 commits |
| Stoplight Elements | 2026-11-21 | 16 | 215 | SmartBear staff. Most commits are dependency updates |
| OpenAPI Explorer | 2026-11-18 | 11 | 8 | Authress, about 30 commits in 2026 |
| Kong | 2026-12-16 | 89 | 2 | Kong |
| Kagger | Not checked | First published 2026-12-21 | Not checked | One person |

Published advisories, from the GitHub advisory database:

- **Swagger UI:** cross-site scripting several times up to 3.23.10, and before 4.1.3 a page could be made to
  load a foreign description from its address. None for version 5.
- **Redoc:** prototype pollution before 2.4.0.
- **Scalar:** 19 in the last four months of 2026. Most are in its server packages and integrations. None is
  listed for `@scalar/api-reference` itself.
- **OpenAPI Explorer:** script injection through its OAuth handler, published on 2026-11-18.
- **RapiDoc, Elements, Kong:** none listed.
- **DOMPurify**, which Swagger UI contains as 3.4.17, had more than 25 advisories in 2026. Two of them,
  for a mode for templates, are fixed only in 3.4.18 and 3.5.0. Whether Swagger UI uses that mode was not
  checked.

### Licences

| Viewer | Licence | Lists the parts of its bundle | To note |
| --- | --- | --- | --- |
| Swagger UI | Apache-2.0, with a `NOTICE` | Yes | DOMPurify is under Apache-2.0 or MPL-2.0, and we may choose Apache-2.0 |
| Redoc | MIT | No | Some notices are left in the file |
| Scalar | MIT | Only one part | |
| RapiDoc | MIT | Yes, with full texts | MIT, ISC and BSD-3-Clause only |
| Stoplight Elements | Apache-2.0 | Yes | Font Awesome icons are CC BY 4.0, which asks for credit |
| OpenAPI Explorer | Apache-2.0 | No | Its direct dependencies that were checked are MIT or Apache-2.0 |
| Kong | Apache-2.0 | No | |
| Kagger | MIT | No | Its fonts are under the SIL OFL 1.1 |

### The prototype

Lines without comments and blank lines:

| File | Lines |
| --- | --- |
| `openapi.ts`: follows `$ref`, joins `allOf`, names types, makes examples | 166 |
| `ApiPage`, `ApiReference`, `OperationDetail`, `SchemaFields`, `Markdown` | 289 |
| `RequestConsole`, and a stand-in for the CSRF token | 164 |

- It has no new dependency. It uses the UI's own page, section, field, select, dialog and copy components.
- It passes `svelte-check` with warnings as errors. It was tried in Chromium at 1280 and 390 pixels, and one
  write was sent in WebKit.
- The page and its script are loaded only when opened. The rest of the UI grew by about 4 KB raw.
- It leaves out a bearer token field, curl commands, `anyOf` and other keywords, translations and tests. Its
  README has the list.

## Inferred

### Licence duties

This is a reading of the licences, not legal advice. Whoever distributes the binary must pass on the licence
text and copyright lines, for Apache-2.0 also the `NOTICE`, and the notices of the bundled parts. A text file
embedded beside the viewer does that, as `ui/svelte/public/icons-license.txt` does for the icons. For Redoc,
Scalar, OpenAPI Explorer and Kong we would first have to list the parts ourselves.

### Finishing our own viewer

- **Size:** about 900 to 1,100 lines with tests, and 10 to 12 KB in the binary.
- **Left to do:** the real CSRF token, a decision on a token field, an error state with a retry, a link in the
  navigation, Playwright tests, and a design review.
- **Effort:** under an hour of work for a coding agent, plus the review. There is no basis here for an
  estimate in a person's days.
- **Main risk:** the description uses a keyword that the viewer ignores, and the page is silently incomplete.
  A test over the checked-in description that fails on an unknown keyword would prevent it.
- **Upkeep:** the UI's components may change under it. It has no releases or advisories to follow. Svelte
  escapes text, and the prototype never inserts HTML.

### Embedding

- Browsers accept brotli only over HTTPS, and most home servers use plain HTTP. So gzip is the figure that
  counts.
- A page on the same origin as the UI can act with the user's session. A viewer that needs a looser policy or
  has a script injection is therefore a risk to the whole server, not only to its documentation.
- The browser does the drawing, so a Raspberry Pi only sends the file.

### Other ways

| Way | Adds to the binary | For and against |
| --- | --- | --- |
| Only the JSON, and a text on opening it elsewhere | 0 | No work. Desktop viewers can open it. Nothing to read on the server itself |
| A page that loads a viewer from a CDN | Under 14 KB | Fails without internet, tells a third party, and needs a policy that allows its script |
| A build tag | 0 or the full size | Two binaries to build, test and explain, to save 0.5 MB |
| A file to download separately | A few KB | One more thing to install, check and keep at the right version |
| A third-party viewer as a page of the UI | The same as embedding | Loaded only when opened, as any embedded file is. Its styles can clash with ours, so a page of its own is simpler |
| Our own as a page of the UI | 7 to 8 KB | Needs the UI to be embedded first |

The plan serves `/api/docs` without signing in. A page inside the UI would normally be behind the login,
unless it gets a frame of its own.

### Ruled out

- **Kagger** did best of all in the tests, but it was ten days old. Worth another look in a year.
- **[data-fair/openapi-viewer](https://github.com/data-fair/openapi-viewer)** has a server of its own.
- **`openapi-ui`, `openapi-viewer`, `redoc-try-it-out`** on npm: no release since 2022. `openapi-ui-dist`: none
  since 2024, and no licence in its npm entry.
- **Zudoku, Fumadocs, vitepress-openapi and the Docusaurus and Starlight plugins** build whole documentation
  sites.
- **Kong's renderer** is the largest and needs `'unsafe-eval'`.

## Not verified

- Anything on a Raspberry Pi, on a real phone, in Firefox, or with a screen reader.
- The real description, which does not exist yet.
- Whether the bundles without a list contain a part under another licence.
- A successful write from OpenAPI Explorer, Elements, Kagger and Kong, and accessibility beyond the first
  view.
- Whether RapiDoc's refused inline styles matter on pages that were not looked at.
- Redoc 2, and a smaller build of Swagger UI made from its source.

## Sources

- npm packages: [swagger-ui-dist](https://www.npmjs.com/package/swagger-ui-dist),
  [redoc](https://www.npmjs.com/package/redoc),
  [@scalar/api-reference](https://www.npmjs.com/package/@scalar/api-reference),
  [rapidoc](https://www.npmjs.com/package/rapidoc),
  [@stoplight/elements](https://www.npmjs.com/package/@stoplight/elements),
  [openapi-explorer](https://www.npmjs.com/package/openapi-explorer),
  [@kong/spec-renderer](https://www.npmjs.com/package/@kong/spec-renderer),
  [api-kagger](https://www.npmjs.com/package/api-kagger), with their licence files and READMEs
- [Telemetry in Redoc](https://redocly.com/docs/redoc/v3.x/telemetry), which says that it is on by default
- [Configuration of Scalar](https://scalar.com/products/api-references/configuration), which says that the
  open-source version tracks nothing
- [GitHub advisory database](https://github.com/advisories), for example
  [GHSA-qrmm-w75w-3wpx](https://github.com/advisories/GHSA-qrmm-w75w-3wpx) for Swagger UI and
  [GHSA-9rhg-254w-fh9x](https://github.com/advisories/GHSA-9rhg-254w-fh9x) for Redoc
- Maintenance figures: the GitHub API and the npm registry, on 2026-12-31
